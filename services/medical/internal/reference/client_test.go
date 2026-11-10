package reference

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestHTTPClientSendsServiceToken(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":       playerIDFromPath(r.URL.Path),
			"archived": false,
		})
	}))
	t.Cleanup(server.Close)

	client := NewHTTPClient(server.URL, "service-token", nil)
	if _, err := client.ValidatePlayer(context.Background(), uuid.New()); err != nil {
		t.Fatalf("ValidatePlayer: %v", err)
	}
	if authorization != "Bearer service-token" {
		t.Errorf("Authorization = %q, want Bearer service-token", authorization)
	}
}

func playerIDFromPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2]
}
