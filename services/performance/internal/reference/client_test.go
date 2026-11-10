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
	var authorizations []string
	playerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizations = append(authorizations, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": lastID(r.URL.Path), "archived": false})
	}))
	t.Cleanup(playerServer.Close)

	matchServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizations = append(authorizations, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": lastID(r.URL.Path), "match_date": "2026-10-01"})
	}))
	t.Cleanup(matchServer.Close)

	client := NewHTTPClient(playerServer.URL, matchServer.URL, "service-token", nil)
	playerID := uuid.New()
	matchID := uuid.New()
	if _, err := client.ValidatePlayer(context.Background(), playerID); err != nil {
		t.Fatalf("ValidatePlayer: %v", err)
	}
	if _, err := client.ValidateMatch(context.Background(), matchID); err != nil {
		t.Fatalf("ValidateMatch: %v", err)
	}

	if len(authorizations) != 2 {
		t.Fatalf("authorization headers = %d, want 2", len(authorizations))
	}
	for _, header := range authorizations {
		if header != "Bearer service-token" {
			t.Errorf("Authorization = %q, want Bearer service-token", header)
		}
	}
}

func lastID(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2]
}
