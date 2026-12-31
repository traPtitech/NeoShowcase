package traq

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestActiveUserID(t *testing.T) {
	const active = `[{"name":"alice","state":1,"id":"uuid","bot":false}]`
	for _, tc := range []struct{ body, want string }{
		{active, "uuid"},
		{`[]`, ""},
		{`[{"name":"alice","state":0,"id":"uuid"}]`, ""},
		{`[{"name":"alice","state":2,"id":"uuid"}]`, ""},
		{`[{"name":"alice","state":1,"id":"uuid","bot":true}]`, ""},
		{`[{"name":"other","state":1,"id":"uuid"}]`, ""},
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RequestURI() != "/api/v3/users?name=alice" || r.Header.Get("Authorization") != "Bearer service" {
				w.WriteHeader(400)
				return
			}
			_, _ = w.Write([]byte(tc.body))
		}))
		d, err := NewDirectory(server.URL, "service")
		require.NoError(t, err)
		d.client.Transport = server.Client().Transport
		got, err := d.ActiveUserID(t.Context(), "alice")
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
		server.Close()
		_, err = d.ActiveUserID(t.Context(), "alice")
		require.Error(t, err)
	}
}
