package storage

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testDrive(t *testing.T, handler http.HandlerFunc) (*Drive, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	d, err := NewDrive("client", "secret", "refresh", "folder123456789")
	if err != nil {
		t.Fatal(err)
	}
	d.Client = server.Client()
	d.TokenURL = server.URL + "/token"
	d.APIBase = server.URL + "/drive/v3"
	d.UploadBase = server.URL + "/upload/drive/v3"
	return d, server
}

func TestEnsureArchiveFolderCreateAndReuse(t *testing.T) {
	created := false
	creates := 0
	d, server := testDrive(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/token":
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "test-access-token"})
		case r.URL.Path == "/drive/v3/files" && r.Method == http.MethodGet:
			files := []map[string]string{}
			if created {
				files = append(files, map[string]string{"id": "appfolder123456789"})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"files": files})
		case r.URL.Path == "/drive/v3/files" && r.Method == http.MethodPost:
			creates++
			var meta struct {
				Name          string
				MimeType      string
				AppProperties map[string]string
			}
			if err := json.NewDecoder(r.Body).Decode(&meta); err != nil || meta.Name != archiveFolderName || meta.MimeType != "application/vnd.google-apps.folder" || meta.AppProperties["researchos_archive"] != "primary" {
				t.Errorf("invalid folder metadata: %+v %v", meta, err)
			}
			created = true
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "appfolder123456789"})
		case r.URL.Path == "/drive/v3/files/appfolder123456789":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "appfolder123456789", "mimeType": "application/vnd.google-apps.folder", "capabilities": map[string]bool{"canAddChildren": true}})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	defer server.Close()
	for range 2 {
		id, err := d.EnsureArchiveFolder(context.Background())
		if err != nil || id != "appfolder123456789" {
			t.Fatalf("ensure folder: %s %v", id, err)
		}
	}
	if creates != 1 || d.FolderID != "folder123456789" {
		t.Fatalf("unexpected create count=%d or configured folder mutation", creates)
	}
}

func TestDriveRejectsInvalidCredentialsWithoutFolderRequest(t *testing.T) {
	calls := 0
	d, server := testDrive(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusUnauthorized)
	})
	defer server.Close()
	if err := d.CheckFolder(context.Background()); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unsafe error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("unexpected API calls: %d", calls)
	}
}

func TestDriveVerifiedUploadAndDedup(t *testing.T) {
	data := []byte("verified research artifact")
	local, err := New(t.TempDir(), 1024)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := local.PutBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	created := false
	requests := 0
	d, server := testDrive(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch {
		case r.URL.Path == "/token":
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "test-access-token"})
		case r.URL.Path == "/drive/v3/files/folder123456789":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "folder123456789", "mimeType": "application/vnd.google-apps.folder", "capabilities": map[string]bool{"canAddChildren": true}})
		case r.URL.Path == "/drive/v3/files" && r.Method == http.MethodGet:
			files := []map[string]string{}
			if created {
				files = append(files, map[string]string{"id": "file123456789"})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"files": files})
		case r.URL.Path == "/upload/drive/v3/files" && r.Method == http.MethodPost:
			w.Header().Set("Location", "http://"+r.Host+"/upload/drive/v3/files/session123")
		case r.URL.Path == "/upload/drive/v3/files/session123" && r.Method == http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			if string(body) != string(data) {
				t.Errorf("wrong uploaded bytes")
			}
			created = true
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "file123456789"})
		case r.URL.Path == "/drive/v3/files/file123456789" && r.URL.Query().Get("alt") == "media":
			_, _ = w.Write(data)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	defer server.Close()
	first, err := d.PutVerified(context.Background(), local, artifact, "application/pdf")
	if err != nil || first.ID != "file123456789" {
		t.Fatalf("first upload: %+v %v", first, err)
	}
	before := requests
	second, err := d.PutVerified(context.Background(), local, artifact, "application/pdf")
	if err != nil || second.ID != first.ID || requests-before != 4 {
		t.Fatalf("dedup: %+v %v requests=%d", second, err, requests-before)
	}
}

func TestDriveRejectsCorruptRemote(t *testing.T) {
	local, err := New(t.TempDir(), 1024)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := local.PutBytes([]byte("original"))
	if err != nil {
		t.Fatal(err)
	}
	d, server := testDrive(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/token":
			_, _ = w.Write([]byte(`{"access_token":"token"}`))
		case r.URL.Path == "/drive/v3/files/folder123456789":
			_, _ = w.Write([]byte(`{"id":"folder123456789","mimeType":"application/vnd.google-apps.folder","capabilities":{"canAddChildren":true}}`))
		case r.URL.Path == "/drive/v3/files":
			_, _ = w.Write([]byte(`{"files":[{"id":"file123456789"}]}`))
		case r.URL.Path == "/drive/v3/files/file123456789":
			_, _ = w.Write([]byte("corrupted"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	defer server.Close()
	if _, err := d.PutVerified(context.Background(), local, artifact, "application/pdf"); err == nil {
		t.Fatal("corrupt Drive artifact accepted")
	}
}

func TestDriveGetVerifiedBoundsAndRejectsCorruption(t *testing.T) {
	data := []byte("%PDF-verified archive bytes")
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	d, server := testDrive(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_, _ = w.Write([]byte(`{"access_token":"token"}`))
		case "/drive/v3/files/file123456789":
			_, _ = w.Write(data)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	defer server.Close()
	local, err := New(t.TempDir(), 1024)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.GetVerified(context.Background(), local, "file123456789", hash, int64(len(data)))
	if err != nil || got.SHA256 != hash || got.Size != int64(len(data)) {
		t.Fatalf("valid download: %+v %v", got, err)
	}
	bad := fmt.Sprintf("%x", sha256.Sum256([]byte("other")))
	if _, err := d.GetVerified(context.Background(), local, "file123456789", bad, int64(len(data))); err == nil {
		t.Fatal("corrupt remote content was accepted")
	}
	if _, err := d.GetVerified(context.Background(), local, "bad", hash, int64(len(data))); err == nil {
		t.Fatal("invalid remote ID was accepted")
	}
	if err := os.WriteFile(filepath.Join(local.Root, filepath.FromSlash(got.Key)), []byte("tampered local cache"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := d.GetVerified(context.Background(), local, "file123456789", hash, int64(len(data))); err == nil {
		t.Fatal("tampered local CAS entry was accepted")
	}
}
