package web

import "testing"

func TestWebsiteRoutingRule(t *testing.T) {
	tests := []struct{ name, prefix, want string }{
		{"root", "/", "Host(`example.com`)"},
		{"nested", "/docs", "Host(`example.com`) && PathPrefix(`/docs`)"},
		{"empty", "", "Host(`example.com`) && PathPrefix(``)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WebsiteRoutingRule("example.com", tt.prefix); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
