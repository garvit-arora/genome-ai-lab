package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// Drive is an optional archive for already hashed local artifacts. It never
// supplies authority for scientific claims or replaces the local copy.
type Drive struct {
	Client       *http.Client
	ClientID     string
	ClientSecret string
	Refresh      string
	FolderID     string
	TokenURL     string
	APIBase      string
	UploadBase   string
}

type DriveFile struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size_bytes"`
}

var driveID = regexp.MustCompile(`^[A-Za-z0-9_-]{10,}$`)

const archiveFolderName = "ResearchOS Archive"

// EnsureArchiveFolder finds or creates this app's dedicated Drive folder.
// A failed create may have succeeded remotely; callers can safely rerun the
// lookup before attempting another create. It never touches an existing
// user-owned folder outside this app's drive.file grant.
func (d *Drive) EnsureArchiveFolder(ctx context.Context) (string, error) {
	token, err := d.accessToken(ctx)
	if err != nil {
		return "", err
	}
	query := "trashed = false and mimeType = 'application/vnd.google-apps.folder' and appProperties has { key='researchos_archive' and value='primary' }"
	endpoint := d.APIBase + "/files?fields=nextPageToken,files(id)&pageSize=2&q=" + url.QueryEscape(query)
	resp, err := d.do(ctx, token, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return "", fmt.Errorf("Drive archive folder lookup failed (HTTP %d)", resp.StatusCode)
	}
	var found struct {
		Files         []struct{ ID string }
		NextPageToken string
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&found)
	resp.Body.Close()
	if err != nil || len(found.Files) > 1 || found.NextPageToken != "" {
		return "", errors.New("Drive archive folder lookup ambiguous or invalid")
	}
	if len(found.Files) == 1 {
		id := found.Files[0].ID
		if !driveID.MatchString(id) {
			return "", errors.New("Drive archive folder ID invalid")
		}
		candidate := *d
		candidate.FolderID = id
		if err := candidate.checkFolder(ctx, token); err != nil {
			return "", err
		}
		return id, nil
	}
	meta := map[string]any{"name": archiveFolderName, "mimeType": "application/vnd.google-apps.folder", "appProperties": map[string]string{"researchos_archive": "primary"}}
	encoded, _ := json.Marshal(meta)
	resp, err = d.do(ctx, token, http.MethodPost, d.APIBase+"/files?fields=id", bytes.NewReader(encoded), "application/json; charset=UTF-8")
	if err != nil {
		return "", errors.New("Drive folder create outcome uncertain; rerun setup to reconcile")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("Drive folder create failed (HTTP %d)", resp.StatusCode)
	}
	var created struct{ ID string }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&created); err != nil || !driveID.MatchString(created.ID) {
		return "", errors.New("Drive folder create response invalid; rerun setup to reconcile")
	}
	candidate := *d
	candidate.FolderID = created.ID
	if err := candidate.checkFolder(ctx, token); err != nil {
		return "", err
	}
	return created.ID, nil
}

func NewDrive(clientID, clientSecret, refresh, folderID string) (*Drive, error) {
	if clientID == "" || clientSecret == "" || refresh == "" || !driveID.MatchString(folderID) {
		return nil, errors.New("Drive OAuth credentials or folder ID are missing or invalid")
	}
	return &Drive{Client: &http.Client{Timeout: 180 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		ClientID: clientID, ClientSecret: clientSecret, Refresh: refresh, FolderID: folderID,
		TokenURL: "https://oauth2.googleapis.com/token", APIBase: "https://www.googleapis.com/drive/v3", UploadBase: "https://www.googleapis.com/upload/drive/v3"}, nil
}

func (d *Drive) client() *http.Client {
	if d.Client != nil {
		return d.Client
	}
	return &http.Client{Timeout: 180 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (d *Drive) accessToken(ctx context.Context) (string, error) {
	values := url.Values{"client_id": {d.ClientID}, "client_secret": {d.ClientSecret}, "refresh_token": {d.Refresh}, "grant_type": {"refresh_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.TokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := d.client().Do(req)
	if err != nil {
		return "", errors.New("Drive token endpoint unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var rejected struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&rejected)
		switch rejected.Error {
		case "invalid_client", "invalid_grant", "unauthorized_client":
			return "", fmt.Errorf("Drive OAuth refresh rejected: %s (HTTP %d)", rejected.Error, resp.StatusCode)
		default:
			return "", fmt.Errorf("Drive OAuth refresh rejected (HTTP %d)", resp.StatusCode)
		}
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&token); err != nil || token.AccessToken == "" {
		return "", errors.New("Drive OAuth response invalid")
	}
	return token.AccessToken, nil
}

func (d *Drive) do(ctx context.Context, token, method, endpoint string, body io.Reader, contentType string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := d.client().Do(req)
	if err != nil {
		return nil, errors.New("Drive API unavailable")
	}
	return resp, nil
}

// CheckFolder only reads metadata. It fails closed when the configured folder
// is inaccessible, trashed, not a folder, or cannot accept a child.
func (d *Drive) CheckFolder(ctx context.Context) error {
	token, err := d.accessToken(ctx)
	if err != nil {
		return err
	}
	return d.checkFolder(ctx, token)
}

func (d *Drive) checkFolder(ctx context.Context, token string) error {
	endpoint := d.APIBase + "/files/" + url.PathEscape(d.FolderID) + "?fields=id,mimeType,trashed,capabilities(canAddChildren)"
	resp, err := d.do(ctx, token, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Drive folder metadata rejected (HTTP %d)", resp.StatusCode)
	}
	var folder struct {
		ID, MimeType string
		Trashed      bool
		Capabilities struct{ CanAddChildren bool }
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&folder); err != nil {
		return errors.New("Drive folder metadata invalid")
	}
	if folder.ID != d.FolderID || folder.MimeType != "application/vnd.google-apps.folder" || folder.Trashed || !folder.Capabilities.CanAddChildren {
		return errors.New("Drive folder is not writable by this OAuth client")
	}
	return nil
}

// PutVerified uploads an immutable local artifact and downloads it again before
// accepting a remote ID. A failed or uncertain transfer leaves the local copy.
func (d *Drive) PutVerified(ctx context.Context, local *Store, artifact PutResult, mediaType string) (DriveFile, error) {
	if local == nil || !shaRe.MatchString(artifact.SHA256) || artifact.Key != artifact.SHA256[:2]+"/"+artifact.SHA256 || artifact.Size < 0 || artifact.Size > local.MaxBytes {
		return DriveFile{}, errors.New("invalid local artifact")
	}
	if err := local.Verify(artifact.Key, artifact.SHA256, artifact.Size); err != nil {
		return DriveFile{}, err
	}
	token, err := d.accessToken(ctx)
	if err != nil {
		return DriveFile{}, err
	}
	if err := d.checkFolder(ctx, token); err != nil {
		return DriveFile{}, err
	}
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	if existing, err := d.findByHash(ctx, token, artifact.SHA256); err != nil {
		return DriveFile{}, err
	} else if existing != "" {
		if err := d.verifyRemote(ctx, token, existing, artifact.SHA256, artifact.Size); err != nil {
			return DriveFile{}, err
		}
		return DriveFile{ID: existing, SHA256: artifact.SHA256, Size: artifact.Size}, nil
	}
	name := artifact.SHA256
	if mediaType == "application/pdf" {
		name += ".pdf"
	}
	meta := map[string]any{"name": name, "mimeType": mediaType, "parents": []string{d.FolderID}, "appProperties": map[string]string{"researchos_sha256": artifact.SHA256}}
	encoded, err := json.Marshal(meta)
	if err != nil {
		return DriveFile{}, err
	}
	initURL := d.UploadBase + "/files?uploadType=resumable&fields=id,size,appProperties"
	resp, err := d.do(ctx, token, http.MethodPost, initURL, bytes.NewReader(encoded), "application/json; charset=UTF-8")
	if err != nil {
		return DriveFile{}, err
	}
	session := resp.Header.Get("Location")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !sameUploadOrigin(session, d.UploadBase) {
		return DriveFile{}, fmt.Errorf("Drive upload initiation failed (HTTP %d)", resp.StatusCode)
	}
	rc, _, err := local.Get(artifact.Key)
	if err != nil {
		return DriveFile{}, err
	}
	defer rc.Close()
	upload, err := d.do(ctx, token, http.MethodPut, session, rc, mediaType)
	if err != nil {
		return DriveFile{}, errors.New("Drive upload outcome uncertain; reconcile by hash before retry")
	}
	defer upload.Body.Close()
	if upload.StatusCode != http.StatusOK && upload.StatusCode != http.StatusCreated {
		return DriveFile{}, fmt.Errorf("Drive upload outcome uncertain (HTTP %d); reconcile by hash", upload.StatusCode)
	}
	var created struct {
		ID   string
		Size string
	}
	if err := json.NewDecoder(io.LimitReader(upload.Body, 16<<10)).Decode(&created); err != nil || !driveID.MatchString(created.ID) {
		return DriveFile{}, errors.New("Drive upload response invalid; reconcile by hash")
	}
	if err := d.verifyRemote(ctx, token, created.ID, artifact.SHA256, artifact.Size); err != nil {
		return DriveFile{}, err
	}
	return DriveFile{ID: created.ID, SHA256: artifact.SHA256, Size: artifact.Size}, nil
}

func sameUploadOrigin(session, base string) bool {
	a, errA := url.Parse(session)
	b, errB := url.Parse(base)
	return errA == nil && errB == nil && a.Scheme == b.Scheme && a.Host == b.Host && a.User == nil && strings.HasPrefix(a.Path, "/upload/drive/v3/files")
}

func (d *Drive) findByHash(ctx context.Context, token, hash string) (string, error) {
	query := "'" + d.FolderID + "' in parents and trashed = false and appProperties has { key='researchos_sha256' and value='" + hash + "' }"
	endpoint := d.APIBase + "/files?fields=files(id),nextPageToken&pageSize=2&q=" + url.QueryEscape(query)
	resp, err := d.do(ctx, token, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Drive dedup lookup failed (HTTP %d)", resp.StatusCode)
	}
	var result struct {
		Files         []struct{ ID string }
		NextPageToken string
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&result); err != nil {
		return "", errors.New("Drive dedup response invalid")
	}
	if len(result.Files) > 1 || result.NextPageToken != "" {
		return "", errors.New("Drive duplicate archive objects require reconciliation")
	}
	if len(result.Files) == 1 {
		return result.Files[0].ID, nil
	}
	return "", nil
}

func (d *Drive) verifyRemote(ctx context.Context, token, id, hash string, size int64) error {
	if !driveID.MatchString(id) {
		return errors.New("invalid Drive file ID")
	}
	endpoint := d.APIBase + "/files/" + url.PathEscape(id) + "?alt=media"
	resp, err := d.do(ctx, token, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Drive download verification failed (HTTP %d)", resp.StatusCode)
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(resp.Body, size+1))
	if err != nil || n != size || hex.EncodeToString(h.Sum(nil)) != hash {
		return errors.New("Drive artifact hash or size mismatch")
	}
	return nil
}

// GetVerified downloads one archived file into a bounded local CAS. The
// expected digest and size come from the authoritative archive record, not
// from Drive metadata or the remote response. A mismatch is never retained.
func (d *Drive) GetVerified(ctx context.Context, local *Store, id, hash string, size int64) (PutResult, error) {
	if local == nil || !driveID.MatchString(id) || !shaRe.MatchString(hash) || size < 1 || size > local.MaxBytes {
		return PutResult{}, errors.New("invalid archived artifact request")
	}
	token, err := d.accessToken(ctx)
	if err != nil {
		return PutResult{}, err
	}
	endpoint := d.APIBase + "/files/" + url.PathEscape(id) + "?alt=media"
	resp, err := d.do(ctx, token, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return PutResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return PutResult{}, fmt.Errorf("Drive archive download failed (HTTP %d)", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(local.Root, "drive-get-*")
	if err != nil {
		return PutResult{}, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, size+1))
	if err != nil || n != size || hex.EncodeToString(h.Sum(nil)) != hash {
		return PutResult{}, errors.New("Drive archive hash or size mismatch")
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return PutResult{}, errors.New("Drive archive staging failed")
	}
	got, err := local.Put(tmp)
	if err != nil {
		return PutResult{}, err
	}
	if err := local.Verify(got.Key, hash, size); err != nil {
		return PutResult{}, errors.New("local archive cache failed verification")
	}
	return got, nil
}
