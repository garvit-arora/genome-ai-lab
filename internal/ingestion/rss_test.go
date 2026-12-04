package ingestion

import (
	"context"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/ailab/researchos/internal/store"
)

type feedTransport func(*http.Request) (*http.Response, error)

func (f feedTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSourceRegistryUniqueAndPendingAdapters(t *testing.T) {
	sources := Sources()
	if len(sources) != 27 {
		t.Fatalf("expected 27 registered sources, got %d", len(sources))
	}
	seen := map[string]bool{}
	pending := 0
	for _, source := range sources {
		if seen[source.Slug] {
			t.Fatalf("duplicate source slug %s", source.Slug)
		}
		seen[source.Slug] = true
		if !strings.HasPrefix(source.URL, "https://") {
			t.Fatalf("non-HTTPS source %s", source.Slug)
		}
		if source.Kind == "html" {
			pending++
			if source.Enabled {
				t.Fatalf("unsupported HTML source enabled: %s", source.Slug)
			}
		}
	}
	if pending != 2 {
		t.Fatalf("expected two disabled HTML candidates, got %d", pending)
	}
}

func TestRSSPermalinkGUIDFallback(t *testing.T) {
	source := Sources()[22]
	if source.Slug != "huggingface-blog" {
		t.Fatal("source order changed")
	}
	feed := `<rss version="2.0"><channel><item><title>Valid research note</title><guid isPermaLink="true">https://huggingface.co/blog/example</guid></item></channel></rss>`
	items, err := parseRSS([]byte(feed), source)
	if err != nil || len(items) != 1 || items[0].CanonicalURL != "https://huggingface.co/blog/example" {
		t.Fatalf("permalink fallback: %v %+v", err, items)
	}
	feed = strings.Replace(feed, `isPermaLink="true"`, `isPermaLink="false"`, 1)
	if _, err := parseRSS([]byte(feed), source); err == nil {
		t.Fatal("non-permalink GUID was accepted as a URL")
	}
}

func TestBAIRUpgradesOnlyItsOwnHTTPArticleLinks(t *testing.T) {
	var bair store.Source
	for _, source := range Sources() {
		if source.Slug == "bair-blog" {
			bair = source
			break
		}
	}
	feed := `<rss><channel><item><title>Research note</title><link>http://bair.berkeley.edu/blog/example/</link></item></channel></rss>`
	items, err := parseRSS([]byte(feed), bair)
	if err != nil || len(items) != 1 || items[0].CanonicalURL != "https://bair.berkeley.edu/blog/example/" {
		t.Fatalf("BAIR link normalization: %v %+v", err, items)
	}
	for _, bad := range []string{
		"http://evil.example/blog/example/", "http://user@bair.berkeley.edu/blog/example/",
	} {
		malicious := strings.Replace(feed, "http://bair.berkeley.edu/blog/example/", bad, 1)
		if _, err := parseRSS([]byte(malicious), bair); err == nil {
			t.Fatalf("accepted unrelated HTTP link %q", bad)
		}
	}
}

func TestRSSRevisionIdentity(t *testing.T) {
	const fixture = `<rss version="2.0"><channel><item><title>Test fixture</title>
	<link>https://arxiv.org/abs/2401.12345v1</link></item></channel></rss>`
	first, err := parseRSS([]byte(fixture), Sources()[0])
	if err != nil || len(first) != 1 {
		t.Fatalf("parse RSS: %v, items=%d", err, len(first))
	}
	second, err := parseRSS([]byte(strings.Replace(fixture, "12345v1", "12345v2", 1)), Sources()[0])
	if err != nil || len(second) != 1 {
		t.Fatalf("parse revision: %v, items=%d", err, len(second))
	}
	if first[0].ArxivID != "2401.12345" || first[0].CanonicalURL != second[0].CanonicalURL || first[0].ContentHash == second[0].ContentHash {
		t.Fatal("arXiv revision should preserve identity and change its content hash")
	}
	for _, bad := range []string{"<html/>", fixture + "<rss/>", "<rss><channel>"} {
		if _, err := parseRSS([]byte(bad), Sources()[0]); err == nil {
			t.Fatalf("accepted malformed feed %q", bad)
		}
	}
}

func TestConditionalFetchAndRegistry(t *testing.T) {
	src := Sources()[1]
	src.ETag = `"cached"`
	calls := 0
	client := &http.Client{Transport: feedTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Header.Get("If-None-Match") != src.ETag {
			t.Fatal("missing validator")
		}
		return &http.Response{StatusCode: 304, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	got, err := Fetch(context.Background(), client, src)
	if err != nil || got.ETag != src.ETag || len(got.Items) != 0 {
		t.Fatalf("304 result = %+v, %v", got, err)
	}
	src.URL = "https://deepmind.google/other"
	if _, err := Fetch(context.Background(), client, src); err == nil || calls != 1 {
		t.Fatal("off-registry URL reached transport")
	}
}

func TestFeedAddressPolicy(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "10.1.2.3", "169.254.169.254", "100.100.100.200", "::1", "::ffff:127.0.0.1", "64:ff9b::a00:1", "2002:7f00:1::"} {
		if isPublic(netip.MustParseAddr(addr)) {
			t.Errorf("accepted %s", addr)
		}
	}
	if !isPublic(netip.MustParseAddr("8.8.8.8")) || !isPublic(netip.MustParseAddr("2606:4700::1111")) {
		t.Fatal("public IPv4 and IPv6 must be supported")
	}
}

func TestOversizedFeedRejected(t *testing.T) {
	client := &http.Client{Transport: feedTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", maxFeedBytes+1)))}, nil
	})}
	if _, err := Fetch(context.Background(), client, Sources()[0]); err == nil || err.Error() != "feed exceeds size limit" {
		t.Fatalf("oversized feed error: %v", err)
	}
}
