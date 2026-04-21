package unregistry

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/psviderski/unregistry/internal/storage/containerd"
)

func TestWithRegistryPrefix(t *testing.T) {
	capture := func(gotPrefix *string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*gotPrefix = containerd.RegistryPrefixFromContext(r.Context())
		})
	}

	t.Run("empty prefix passes through unchanged", func(t *testing.T) {
		var got string
		handler := withRegistryPrefix("", capture(&got))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "minikube:5000"
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if got != "" {
			t.Errorf("expected no prefix, got %q", got)
		}
	})

	t.Run("literal prefix is injected into context", func(t *testing.T) {
		var got string
		handler := withRegistryPrefix("myregistry:5000", capture(&got))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "minikube:5000"
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if got != "myregistry:5000" {
			t.Errorf("expected prefix %q, got %q", "myregistry:5000", got)
		}
	})

	t.Run("RegistryPrefixFromHost injects Host header value", func(t *testing.T) {
		var got string
		handler := withRegistryPrefix(RegistryPrefixFromHost, capture(&got))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "minikube:5000"
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if got != "minikube:5000" {
			t.Errorf("expected prefix %q, got %q", "minikube:5000", got)
		}
	})

	t.Run("RegistryPrefixFromHost with different host", func(t *testing.T) {
		var got string
		handler := withRegistryPrefix(RegistryPrefixFromHost, capture(&got))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "localhost:5001"
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if got != "localhost:5001" {
			t.Errorf("expected prefix %q, got %q", "localhost:5001", got)
		}
	})
}
