package reference

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when an internal reference does not exist.
var ErrNotFound = errors.New("reference not found")

// ErrArchived is returned when an entity is archived and cannot receive new references.
var ErrArchived = errors.New("referenced entity is archived")

// ErrUnavailable is returned when the reference service cannot be reached.
var ErrUnavailable = errors.New("reference service unavailable")

// PlayerReference holds the validated data returned by Player Service.
type PlayerReference struct {
	ID       uuid.UUID
	Archived bool
}

// MatchReference holds the validated data returned by Match Service.
type MatchReference struct {
	ID        uuid.UUID
	MatchDate *time.Time
}

// Validator validates cross-domain player and match references.
type Validator interface {
	ValidatePlayer(ctx context.Context, id uuid.UUID) (PlayerReference, error)
	ValidateMatch(ctx context.Context, id uuid.UUID) (MatchReference, error)
}

// HTTPClient calls the internal reference endpoints over HTTP.
type HTTPClient struct {
	playerURL  string
	matchURL   string
	token      string
	httpClient *http.Client
}

// NewHTTPClient creates an HTTPClient for validating player and match references.
func NewHTTPClient(playerURL, matchURL, token string, client *http.Client) *HTTPClient {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &HTTPClient{
		playerURL:  playerURL,
		matchURL:   matchURL,
		token:      token,
		httpClient: client,
	}
}

type requestIDKey struct{}

// WithRequestID returns a context carrying the request ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func requestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// ValidatePlayer queries GET /internal/v1/players/{id}/reference.
func (c *HTTPClient) ValidatePlayer(ctx context.Context, id uuid.UUID) (PlayerReference, error) {
	url := fmt.Sprintf("%s/internal/v1/players/%s/reference", c.playerURL, id.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return PlayerReference{}, fmt.Errorf("create player reference request: %w", err)
	}

	if reqID := requestIDFromContext(ctx); reqID != "" {
		req.Header.Set("X-Request-ID", reqID)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PlayerReference{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return PlayerReference{}, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return PlayerReference{}, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}

	var body struct {
		ID       string `json:"id"`
		Archived bool   `json:"archived"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return PlayerReference{}, fmt.Errorf("%w: decode response: %v", ErrUnavailable, err)
	}

	playerUUID, err := uuid.Parse(body.ID)
	if err != nil {
		return PlayerReference{}, fmt.Errorf("%w: invalid uuid in response: %v", ErrUnavailable, err)
	}

	if body.Archived {
		return PlayerReference{ID: playerUUID, Archived: true}, ErrArchived
	}

	return PlayerReference{
		ID:       playerUUID,
		Archived: false,
	}, nil
}

// ValidateMatch queries GET /internal/v1/matches/{id}/reference.
func (c *HTTPClient) ValidateMatch(ctx context.Context, id uuid.UUID) (MatchReference, error) {
	url := fmt.Sprintf("%s/internal/v1/matches/%s/reference", c.matchURL, id.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return MatchReference{}, fmt.Errorf("create match reference request: %w", err)
	}

	if reqID := requestIDFromContext(ctx); reqID != "" {
		req.Header.Set("X-Request-ID", reqID)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return MatchReference{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return MatchReference{}, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return MatchReference{}, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}

	var body struct {
		ID        string  `json:"id"`
		MatchDate *string `json:"match_date,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return MatchReference{}, fmt.Errorf("%w: decode response: %v", ErrUnavailable, err)
	}

	matchUUID, err := uuid.Parse(body.ID)
	if err != nil {
		return MatchReference{}, fmt.Errorf("%w: invalid uuid in response: %v", ErrUnavailable, err)
	}

	var parsedDate *time.Time
	if body.MatchDate != nil && *body.MatchDate != "" {
		d, err := time.Parse("2006-01-02", *body.MatchDate)
		if err == nil {
			parsedDate = &d
		}
	}

	return MatchReference{
		ID:        matchUUID,
		MatchDate: parsedDate,
	}, nil
}
