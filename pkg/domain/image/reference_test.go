package image

import (
	"fmt"
	"testing"
)

func TestRepositoryReference(t *testing.T) {
	repository := Repository{Registry: "localhost:5000", Path: "apps/app"}
	reference := repository.WithTag("build")
	if reference.Repository != repository {
		t.Errorf("repository = %#v, want %#v", reference.Repository, repository)
	}
	if got, want := repository.Path, "apps/app"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if got, want := reference.String(), "localhost:5000/apps/app:build"; got != want {
		t.Errorf("reference = %q, want %q", got, want)
	}
}

func TestTaggedName(t *testing.T) {
	if got, want := (TaggedName{Name: "localhost:5000/apps/app", Tag: "build"}).String(), "localhost:5000/apps/app:build"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRepositoryString(t *testing.T) {
	tests := []struct{ registry, path, want string }{
		{"localhost:5000", "apps/team/app", "localhost:5000/apps/team/app"},
		{"registry", "tmp-app", "registry/tmp-app"},
		{"", "app", "/app"},
	}
	for _, tt := range tests {
		repository := Repository{Registry: tt.registry, Path: tt.path}
		if got := fmt.Sprintf("%s", repository); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
