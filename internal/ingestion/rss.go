// Package ingestion imports metadata from explicitly approved research feeds.
package ingestion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/ailab/researchos/internal/store"
)

const maxFeedBytes = 8 << 20

const arxivFeed = "https://rss.arxiv.org/rss/cs.AI+cs.LG+cs.CL+cs.DC"
const labFeed = "https://deepmind.google/blog/rss.xml"

func Sources() []store.Source {
	return []store.Source{
		{Slug: "arxiv", Name: "arXiv CS", Organization: "arXiv", Kind: "rss", URL: arxivFeed, Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "deepmind", Name: "Google DeepMind Blog", Organization: "Google DeepMind", Kind: "rss", URL: labFeed, Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 3600},
		{Slug: "arxiv-vision-robotics", Name: "arXiv Vision and Robotics", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.CV+cs.RO", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-systems", Name: "arXiv Systems and Retrieval", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.OS+cs.SE+cs.IR+cs.CR", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-stat-ml", Name: "arXiv Statistical Machine Learning", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/stat.ML", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "openai-news", Name: "OpenAI News", Organization: "OpenAI", Kind: "rss", URL: "https://openai.com/news/rss.xml", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 3600},
		{Slug: "microsoft-research", Name: "Microsoft Research", Organization: "Microsoft Research", Kind: "rss", URL: "https://www.microsoft.com/en-us/research/feed/", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 3600},
		{Slug: "arxiv-ai", Name: "arXiv Artificial Intelligence", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.AI", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-ml", Name: "arXiv Machine Learning", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.LG", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-cl", Name: "arXiv Computation and Language", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.CL", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-cv", Name: "arXiv Computer Vision", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.CV", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-dc", Name: "arXiv Distributed Computing", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.DC", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-os", Name: "arXiv Operating Systems", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.OS", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-se", Name: "arXiv Software Engineering", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.SE", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-cr", Name: "arXiv Cryptography and Security", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.CR", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-ro", Name: "arXiv Robotics", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.RO", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-ir", Name: "arXiv Information Retrieval", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.IR", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-ne", Name: "arXiv Neural Computing", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.NE", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-pl", Name: "arXiv Programming Languages", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.PL", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-db", Name: "arXiv Databases", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.DB", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-ds", Name: "arXiv Data Structures and Algorithms", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.DS", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "arxiv-pf", Name: "arXiv Performance", Organization: "arXiv", Kind: "rss", URL: "https://rss.arxiv.org/rss/cs.PF", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 10800},
		{Slug: "huggingface-blog", Name: "Hugging Face Blog", Organization: "Hugging Face", Kind: "rss", URL: "https://huggingface.co/blog/feed.xml", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 3600},
		{Slug: "pytorch-blog", Name: "PyTorch Blog", Organization: "PyTorch", Kind: "rss", URL: "https://pytorch.org/blog/feed/", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 3600},
		{Slug: "bair-blog", Name: "Berkeley AI Research Blog", Organization: "BAIR", Kind: "rss", URL: "https://bair.berkeley.edu/blog/feed.xml", Enabled: true, ParserVersion: "rss-v1", PollIntervalSecond: 3600},
		{Slug: "anthropic-research", Name: "Anthropic Research", Organization: "Anthropic", Kind: "html", URL: "https://www.anthropic.com/research", Enabled: false, ParserVersion: "html-v1", PollIntervalSecond: 7200},
		{Slug: "thinking-machines-blog", Name: "Thinking Machines Blog", Organization: "Thinking Machines Lab", Kind: "html", URL: "https://thinkingmachines.ai/blog/", Enabled: false, ParserVersion: "html-v1", PollIntervalSecond: 7200},
	}
}

func approvedHost(host string) bool {
	for _, source := range Sources() {
		endpoint, err := url.Parse(source.URL)
		if err == nil && endpoint.Host == host {
			return true
		}
	}
	return false
}

// No proxies or redirects are permitted. Dial the address already checked by
// the transport so a second DNS lookup cannot change the destination.
func NewClient() *http.Client {
	return &http.Client{
		Timeout:       25 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			DialContext:            dialPublic,
			TLSHandshakeTimeout:    8 * time.Second,
			ResponseHeaderTimeout:  10 * time.Second,
			MaxResponseHeaderBytes: 64 << 10,
			IdleConnTimeout:        30 * time.Second,
		},
	}
}

var nonPublic = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

var globalIPv6 = netip.MustParsePrefix("2000::/3")

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || (ip.Is6() && !globalIPv6.Contains(ip)) {
		return false
	}
	for _, prefix := range nonPublic {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || port != "443" || !approvedHost(host) {
		return nil, fmt.Errorf("feed destination is outside policy")
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(addresses) == 0 {
		return nil, fmt.Errorf("feed DNS lookup failed")
	}
	for _, ip := range addresses {
		if !isPublic(ip) {
			return nil, fmt.Errorf("feed DNS returned a non-public address")
		}
	}
	dialer := net.Dialer{Timeout: 4 * time.Second}
	for _, ip := range addresses {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, fmt.Errorf("feed connection failed")
}

type Snapshot struct {
	Items              []store.PublicationInput
	ETag, LastModified string
}

// Poll persists each version before advancing the source validators. An
// interrupted poll can replay its input without duplicating the current version.
func Poll(ctx context.Context, st *store.Store, client *http.Client, src store.Source) (int, error) {
	snapshot, err := Fetch(ctx, client, src)
	count := 0
	if err == nil {
		for _, item := range snapshot.Items {
			if _, err = st.UpsertPublication(ctx, src.TenantID, item); err != nil {
				break
			}
			count++
		}
	}
	if err != nil {
		// Store a bounded category, never raw upstream content or driver errors.
		if ctx.Err() != nil {
			return count, err
		}
		return count, errors.Join(err, st.MarkSourceFailure(ctx, src.ID, "feed fetch or import failed", src.PollIntervalSecond))
	}
	return count, st.MarkSourceSuccess(ctx, src.ID, snapshot.ETag, snapshot.LastModified, src.PollIntervalSecond)
}

func Fetch(ctx context.Context, client *http.Client, src store.Source) (Snapshot, error) {
	approved := false
	for _, source := range Sources() {
		if src.Kind == source.Kind && src.URL == source.URL {
			approved = true
			break
		}
	}
	if !approved {
		return Snapshot{}, fmt.Errorf("source is outside the approved RSS registry")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return Snapshot{}, err
	}
	req.Header.Set("User-Agent", "ResearchOS/0.1 (research metadata RSS reader)")
	req.Header.Set("If-None-Match", src.ETag)
	req.Header.Set("If-Modified-Since", src.LastModified)
	resp, err := client.Do(req)
	if err != nil {
		return Snapshot{}, fmt.Errorf("feed request failed: %w", err)
	}
	defer resp.Body.Close()
	out := Snapshot{ETag: resp.Header.Get("ETag"), LastModified: resp.Header.Get("Last-Modified")}
	switch resp.StatusCode {
	case http.StatusNotModified:
		if src.ETag == "" && src.LastModified == "" {
			return Snapshot{}, fmt.Errorf("unexpected 304 without a cached validator")
		}
		if out.ETag == "" {
			out.ETag = src.ETag
		}
		if out.LastModified == "" {
			out.LastModified = src.LastModified
		}
		return out, nil
	case http.StatusOK:
	default:
		return Snapshot{}, fmt.Errorf("feed returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedBytes+1))
	if err != nil {
		return Snapshot{}, fmt.Errorf("read feed: %w", err)
	}
	if len(body) > maxFeedBytes {
		return Snapshot{}, fmt.Errorf("feed exceeds size limit")
	}
	out.Items, err = parseRSS(body, src)
	return out, err
}

type rssItem struct {
	Title string `xml:"title"`
	Link  string `xml:"link"`
	GUID  struct {
		Permalink string `xml:"isPermaLink,attr"`
		Value     string `xml:",chardata"`
	} `xml:"guid"`
	Description string   `xml:"description"`
	Date        string   `xml:"pubDate"`
	Category    []string `xml:"category"`
}

var arxivID = regexp.MustCompile(`^((?:[0-9]{4}\.[0-9]{4,5}|[a-z][a-z.-]*/[0-9]{7}))(v[1-9][0-9]*)?$`)

func parseRSS(body []byte, src store.Source) ([]store.PublicationInput, error) {
	var doc struct {
		XMLName xml.Name `xml:"rss"`
		Channel *struct {
			Items []rssItem `xml:"item"`
		} `xml:"channel"`
	}
	decoder := xml.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&doc); err != nil || doc.Channel == nil {
		return nil, fmt.Errorf("invalid RSS document")
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		switch value := token.(type) {
		case xml.Comment:
			if err == nil {
				continue
			}
		case xml.CharData:
			if err == nil && strings.TrimSpace(string(value)) == "" {
				continue
			}
		}
		return nil, fmt.Errorf("invalid data after RSS document")
	}
	items := make([]store.PublicationInput, 0, len(doc.Channel.Items))
	for _, item := range doc.Channel.Items {
		itemURL := strings.TrimSpace(item.Link)
		if itemURL == "" && strings.EqualFold(item.GUID.Permalink, "true") {
			itemURL = strings.TrimSpace(item.GUID.Value)
		}
		link, err := url.Parse(itemURL)
		title := strings.TrimSpace(item.Title)
		// BAIR's own RSS feed emits http article URLs even though its site
		// supports HTTPS. Upgrade only exact same-host article links.
		if err == nil && src.Slug == "bair-blog" && link.Scheme == "http" && link.Host == "bair.berkeley.edu" && link.User == nil {
			link.Scheme = "https"
		}
		if err != nil || link.Scheme != "https" || link.User != nil || link.Hostname() == "" || title == "" {
			return nil, fmt.Errorf("invalid RSS item title or link")
		}
		link.Fragment = ""
		in := store.PublicationInput{Kind: "article", Title: title, CanonicalURL: link.String(), SourceID: src.ID,
			Metadata: map[string]any{"source_url": src.URL, "categories": item.Category, "item_url": link.String()}}
		if strings.HasPrefix(src.URL, "https://rss.arxiv.org/rss/") {
			match := arxivID.FindStringSubmatch(strings.TrimPrefix(link.Path, "/abs/"))
			if link.Host != "arxiv.org" || !strings.HasPrefix(link.Path, "/abs/") || match == nil {
				return nil, fmt.Errorf("invalid arXiv article URL")
			}
			in.Kind, in.ArxivID = "paper", match[1]
			in.CanonicalURL = "https://arxiv.org/abs/" + in.ArxivID
		}
		if date, err := http.ParseTime(item.Date); err == nil {
			in.PublishedAt = &date
		} else if date, err := time.Parse(time.RFC1123Z, item.Date); err == nil {
			date = date.UTC()
			in.PublishedAt = &date
		}
		// Feed descriptions can be HTML and are deliberately excluded from this
		// metadata-only import until a plain-text normalization policy exists.
		content, err := json.Marshal([]string{in.Kind, in.Title, in.CanonicalURL, link.String()})
		if err != nil {
			return nil, err
		}
		in.ContentHash = fmt.Sprintf("%x", sha256.Sum256(content))
		items = append(items, in)
	}
	return items, nil
}
