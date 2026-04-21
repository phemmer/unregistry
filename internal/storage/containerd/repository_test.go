package containerd

import (
	"context"
	"testing"

	"github.com/distribution/reference"
)

func mustParseName(s string) reference.Named {
	n, err := reference.WithName(s)
	if err != nil {
		panic(err)
	}
	return n
}

func TestNewRepositoryCanonicalName(t *testing.T) {
	tests := []struct {
		name     string
		repoName string
		prefix   string
		wantRef  string
	}{
		{
			name:     "no prefix normalizes bare name to docker.io/library",
			repoName: "myimage",
			prefix:   "",
			wantRef:  "docker.io/library/myimage",
		},
		{
			name:     "no prefix preserves qualified name",
			repoName: "ghcr.io/org/myimage",
			prefix:   "",
			wantRef:  "ghcr.io/org/myimage",
		},
		{
			name:     "prefix prepended to bare name",
			repoName: "myimage",
			prefix:   "minikube:5000",
			wantRef:  "minikube:5000/myimage",
		},
		{
			name:     "prefix prepended to flat underscore name",
			repoName: "ghcr.io_org_myimage",
			prefix:   "minikube:5000",
			wantRef:  "minikube:5000/ghcr.io_org_myimage",
		},
		{
			name:     "prefix prepended to slash-separated name",
			repoName: "ghcr.io/org/myimage",
			prefix:   "minikube:5000",
			wantRef:  "minikube:5000/ghcr.io/org/myimage",
		},
		{
			name:     "prefix with path component",
			repoName: "myimage",
			prefix:   "example.com:1234/foo",
			wantRef:  "example.com:1234/foo/myimage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name := mustParseName(tt.repoName)
			repo := newRepository(nil, name, tt.prefix)
			if got := repo.canonicalName.String(); got != tt.wantRef {
				t.Errorf("canonicalName = %q, want %q", got, tt.wantRef)
			}
		})
	}
}

func TestRegistryPrefixContext(t *testing.T) {
	t.Run("empty context returns empty string", func(t *testing.T) {
		got := RegistryPrefixFromContext(context.Background())
		if got != "" {
			t.Errorf("expected empty prefix, got %q", got)
		}
	})

	t.Run("stored prefix is retrieved", func(t *testing.T) {
		ctx := WithRegistryPrefix(context.Background(), "minikube:5000")
		got := RegistryPrefixFromContext(ctx)
		if got != "minikube:5000" {
			t.Errorf("expected %q, got %q", "minikube:5000", got)
		}
	})

	t.Run("later value overrides earlier", func(t *testing.T) {
		ctx := WithRegistryPrefix(context.Background(), "first:5000")
		ctx = WithRegistryPrefix(ctx, "second:5000")
		got := RegistryPrefixFromContext(ctx)
		if got != "second:5000" {
			t.Errorf("expected %q, got %q", "second:5000", got)
		}
	})
}
