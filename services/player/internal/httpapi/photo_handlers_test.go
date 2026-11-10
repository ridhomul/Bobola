package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/photo"
	"github.com/ridhomul/Bobola/services/player/internal/player"
)

type fakePhotoStore struct {
	savedPath string
	savedData []byte
	saveErr   error

	openFile *os.File
	openErr  error

	deleted   bool
	deleteErr error
}

func (f *fakePhotoStore) Save(_ context.Context, _ uuid.UUID, data []byte) (string, error) {
	f.savedData = data
	return f.savedPath, f.saveErr
}

func (f *fakePhotoStore) Open(context.Context, string) (io.ReadSeekCloser, error) {
	if f.openErr != nil {
		return nil, f.openErr
	}
	return f.openFile, nil
}

func (f *fakePhotoStore) Delete(context.Context, string) error {
	f.deleted = true
	return f.deleteErr
}

func testPlayerWithPhoto() player.Player {
	value := testPlayer()
	path := value.ID.String() + ".jpg"
	value.ProfilePhotoPath = &path
	return value
}

func pngFile(t *testing.T, width, height int) []byte {
	t.Helper()

	imageData := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			imageData.Set(x, y, color.RGBA{R: 31, G: 92, B: 58, A: 255})
		}
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, imageData); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	return buffer.Bytes()
}

func multipartPhoto(t *testing.T, data []byte) (*bytes.Buffer, string) {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "photo.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return &body, writer.FormDataContentType()
}

func TestUploadPlayerPhoto(t *testing.T) {
	players := &fakePlayerStore{
		found:       testPlayer(),
		photoPlayer: testPlayerWithPhoto(),
	}
	photos := &fakePhotoStore{savedPath: testPlayer().ID.String() + ".jpg"}
	handler := New(fakePinger{}, players, photos, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	body, contentType := multipartPhoto(t, pngFile(t, 64, 64))
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut,
		"/api/v1/players/"+testPlayer().ID.String()+"/photo", body)
	request.Header.Set("Content-Type", contentType)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if len(photos.savedData) == 0 {
		t.Error("normalized photo was not saved")
	}

	var response playerResponse
	if err := decodeJSON(recorder, &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.ProfilePhotoURL == nil ||
		*response.ProfilePhotoURL != "/api/v1/players/"+testPlayer().ID.String()+"/photo" {
		t.Errorf("profile_photo_url = %v", response.ProfilePhotoURL)
	}
}

func TestUploadPlayerPhotoRejectsNonImage(t *testing.T) {
	players := &fakePlayerStore{found: testPlayer()}
	photos := &fakePhotoStore{}
	handler := New(fakePinger{}, players, photos, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	body, contentType := multipartPhoto(t, []byte("not an image"))
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut,
		"/api/v1/players/"+testPlayer().ID.String()+"/photo", body)
	request.Header.Set("Content-Type", contentType)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	var response errorEnvelope
	if err := decodeJSON(recorder, &response); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if response.Error.Code != "validation_error" {
		t.Errorf("code = %q", response.Error.Code)
	}
}

func TestGetPlayerPhoto(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "photo-*.jpg")
	if err != nil {
		t.Fatalf("create temp photo: %v", err)
	}
	if _, err := file.Write([]byte("jpeg")); err != nil {
		t.Fatalf("write temp photo: %v", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatalf("seek temp photo: %v", err)
	}
	t.Cleanup(func() { _ = file.Close() })

	// Open returns the same file; close happens in the handler.
	openCopy, err := os.Open(filepath.Clean(file.Name()))
	if err != nil {
		t.Fatalf("open temp photo copy: %v", err)
	}

	players := &fakePlayerStore{found: testPlayerWithPhoto()}
	photos := &fakePhotoStore{openFile: openCopy}
	handler := New(fakePinger{}, players, photos, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/players/"+testPlayer().ID.String()+"/photo", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
}

func TestGetPlayerPhotoMissing(t *testing.T) {
	players := &fakePlayerStore{found: testPlayer()}
	handler := New(fakePinger{}, players, &fakePhotoStore{}, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/players/"+testPlayer().ID.String()+"/photo", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestDeletePlayerPhoto(t *testing.T) {
	players := &fakePlayerStore{
		found:         testPlayerWithPhoto(),
		clearedPlayer: testPlayer(),
	}
	photos := &fakePhotoStore{}
	handler := New(fakePinger{}, players, photos, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodDelete,
		"/api/v1/players/"+testPlayer().ID.String()+"/photo", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if !photos.deleted {
		t.Error("photo file was not deleted")
	}
}

func TestGetPlayerPhotoStorageUnavailable(t *testing.T) {
	players := &fakePlayerStore{found: testPlayerWithPhoto()}
	photos := &fakePhotoStore{openErr: photo.ErrNotFound}
	handler := New(fakePinger{}, players, photos, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/players/"+testPlayer().ID.String()+"/photo", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func decodeJSON(recorder *httptest.ResponseRecorder, target any) error {
	return json.NewDecoder(recorder.Body).Decode(target)
}
