package config

import "testing"

func TestDevelopmentBinding(t *testing.T) {
	t.Setenv("LAB_ENV", "dev")
	t.Setenv("MAX_CONCURRENT_TASKS", "2")
	t.Setenv("WORKER_ISOLATION", "none")
	for _, tc := range []struct {
		addr    string
		allowed bool
	}{
		{"127.0.0.1:8080", true},
		{"[::1]:8080", true},
		{"0.0.0.0:8080", false},
		{"[::]:8080", false},
		{":8080", false},
	} {
		t.Setenv("LAB_ADDR", tc.addr)
		_, err := Load()
		if (err == nil) != tc.allowed {
			t.Errorf("Load with %q: %v", tc.addr, err)
		}
	}
}
