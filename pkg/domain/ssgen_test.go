package domain

import "testing"

func TestStaticServerDocumentRootPathArtifactDir(t *testing.T) {
	tests := []struct {
		root             StaticServerDocumentRootPath
		artifactID, want string
	}{
		{"/srv/sites", "artifact", "/srv/sites/artifact"},
		{"/srv/sites/", "artifact", "/srv/sites/artifact"},
		{"sites/../sites", "artifact", "sites/artifact"},
	}
	for _, tt := range tests {
		if got := tt.root.ArtifactDir(tt.artifactID); got != tt.want {
			t.Errorf("ArtifactDir(%q, %q) = %q, want %q", tt.root, tt.artifactID, got, tt.want)
		}
	}
}
