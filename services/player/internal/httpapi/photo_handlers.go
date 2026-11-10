package httpapi

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/ridhomul/Bobola/services/player/internal/photo"
	"github.com/ridhomul/Bobola/services/player/internal/policy"
)

func (s *Server) handleUploadPlayerPhoto(w http.ResponseWriter, r *http.Request) {
	if s.players == nil || s.photos == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player photo storage is unavailable", nil)
		return
	}

	id, ok := canonicalPlayerID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if !s.requirePermission(w, r, policy.PlayerUpdate) {
		return
	}

	current, err := s.players.GetByID(r.Context(), id)
	if err != nil {
		s.writePlayerStoreError(w, r, "get player for photo upload", err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, photo.MaxUploadBytes+1<<20)
	if err := r.ParseMultipartForm(photo.MaxUploadBytes); err != nil {
		s.respondPhotoValidationError(w, r, "file", "invalid_format")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		s.respondPhotoValidationError(w, r, "file", "required")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, photo.MaxUploadBytes+1))
	if err != nil {
		s.respondPhotoValidationError(w, r, "file", "invalid_format")
		return
	}

	normalized, err := photo.Normalize(data)
	if err != nil {
		switch {
		case errors.Is(err, photo.ErrTooLarge), errors.Is(err, photo.ErrDimensions):
			s.respondPhotoValidationError(w, r, "file", "out_of_range")
		case errors.Is(err, photo.ErrUnsupported):
			s.respondPhotoValidationError(w, r, "file", "invalid_format")
		default:
			s.logger.Error("normalize profile photo",
				"error", err,
				"request_id", requestIDFromContext(r.Context()),
			)
			s.respondError(w, r, http.StatusInternalServerError, "internal_error",
				"Internal server error", nil)
		}
		return
	}

	storedPath, err := s.photos.Save(r.Context(), id, normalized)
	if err != nil {
		s.logger.Error("save profile photo",
			"error", err,
			"request_id", requestIDFromContext(r.Context()),
		)
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	updated, err := s.players.SetProfilePhoto(r.Context(), id, storedPath)
	if err != nil {
		_ = s.photos.Delete(r.Context(), storedPath)
		s.writePlayerStoreError(w, r, "set profile photo", err)
		return
	}

	if current.ProfilePhotoPath != nil && *current.ProfilePhotoPath != storedPath {
		if err := s.photos.Delete(r.Context(), *current.ProfilePhotoPath); err != nil {
			s.logger.Warn("delete replaced profile photo",
				"error", err,
				"request_id", requestIDFromContext(r.Context()),
			)
		}
	}

	s.respond(w, http.StatusOK, newPlayerResponse(updated))
}

func (s *Server) handleGetPlayerPhoto(w http.ResponseWriter, r *http.Request) {
	if s.players == nil || s.photos == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player photo storage is unavailable", nil)
		return
	}

	id, ok := canonicalPlayerID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if !s.requirePlayerRead(w, r, id) {
		return
	}

	current, err := s.players.GetByID(r.Context(), id)
	if err != nil {
		s.writePlayerStoreError(w, r, "get player for photo", err)
		return
	}
	if current.ProfilePhotoPath == nil {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Player photo not found", nil)
		return
	}

	file, err := s.photos.Open(r.Context(), *current.ProfilePhotoPath)
	if errors.Is(err, photo.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Player photo not found", nil)
		return
	}
	if err != nil {
		s.logger.Error("open profile photo",
			"error", err,
			"request_id", requestIDFromContext(r.Context()),
		)
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Disposition", `inline; filename="`+*current.ProfilePhotoPath+`"`)
	http.ServeContent(w, r, *current.ProfilePhotoPath, time.Time{}, file)
}

func (s *Server) handleDeletePlayerPhoto(w http.ResponseWriter, r *http.Request) {
	if s.players == nil || s.photos == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player photo storage is unavailable", nil)
		return
	}

	id, ok := canonicalPlayerID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if !s.requirePermission(w, r, policy.PlayerUpdate) {
		return
	}

	current, err := s.players.GetByID(r.Context(), id)
	if err != nil {
		s.writePlayerStoreError(w, r, "get player for photo deletion", err)
		return
	}
	if current.ProfilePhotoPath == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if _, err := s.players.ClearProfilePhoto(r.Context(), id); err != nil {
		s.writePlayerStoreError(w, r, "clear profile photo", err)
		return
	}

	if err := s.photos.Delete(r.Context(), *current.ProfilePhotoPath); err != nil {
		s.logger.Warn("delete profile photo file",
			"error", err,
			"request_id", requestIDFromContext(r.Context()),
		)
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) respondPhotoValidationError(w http.ResponseWriter, r *http.Request, field, reason string) {
	s.respondError(w, r, http.StatusBadRequest, "validation_error",
		"Profile photo validation failed",
		[]errorDetail{{Field: field, Reason: reason}})
}
