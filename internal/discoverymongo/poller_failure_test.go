package discoverymongo

import (
	"context"
	"errors"
	"testing"
)

func TestSourceFailureCodeRedactsTransportDetails(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{errors.New("feed returned HTTP 429"), "http_429"},
		{errors.New("feed request failed: https://user:secret@example.com"), "transport_error"},
		{errors.New("invalid RSS document"), "invalid_feed"},
		{errors.New("feed exceeds item limit"), "feed_limit"},
		{context.DeadlineExceeded, "timeout"},
		{errors.New("unexpected remote text: secret"), "feed_error"},
	}
	for _, tc := range cases {
		if got := sourceFailureCode(tc.err); got != tc.want {
			t.Errorf("sourceFailureCode(%q) = %q, want %q", tc.err, got, tc.want)
		}
	}
}
