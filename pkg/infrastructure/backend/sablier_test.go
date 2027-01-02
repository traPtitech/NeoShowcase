package backend

import "testing"

func TestSablierGroupName(t *testing.T) {
	if got, want := SablierGroupName("app-123"), "nsapp-app-123"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
