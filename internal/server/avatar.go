package server

import (
	"io"
	"net/http"

	"github.com/google/uuid"
)

// userAvatarParams names a person's picture, with the version that keeps its address fresh.
type userAvatarParams struct {
	UserID  uuid.UUID `path:"userID" json:"-"`
	Version string    `query:"v" json:"-" description:"Version used to cache the picture's URL."`
}

// GET /users/{userID}/avatar: a person's picture, for anyone signed in to the installation: it
// shows beside their name wherever the name shows (ADR 0084).
func (s *Server) userAvatar(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chiParam(r, "userID"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data, ct, err := s.store.UserAvatar(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	// Its address changes with every upload (?v=), so a copy never goes stale.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(data)
}

// PUT /me/avatar: the caller's picture, a square PNG or JPEG of at most 256 KiB, as a logo is.
func (s *Server) setMyAvatar(w http.ResponseWriter, r *http.Request) {
	// As the name: a dashboard session or a paired app, not an API token.
	p, ok := s.ownerPrincipal(w, r)
	if !ok {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLogoBytes+1))
	if err != nil || len(data) > maxLogoBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "the picture must be at most 256 KiB")
		return
	}
	ct, err := checkSquareImage(data, "picture")
	if err != nil {
		s.fail(w, err)
		return
	}
	if err := s.store.SetUserAvatar(r.Context(), p.UserID, data, ct); err != nil {
		s.fail(w, err)
		return
	}
	s.audit(r, nil, "user.avatar", "user", &p.UserID, nil)
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /me/avatar: back to the caller's initials.
func (s *Server) deleteMyAvatar(w http.ResponseWriter, r *http.Request) {
	p, ok := s.ownerPrincipal(w, r)
	if !ok {
		return
	}
	if err := s.store.SetUserAvatar(r.Context(), p.UserID, nil, ""); err != nil {
		s.fail(w, err)
		return
	}
	s.audit(r, nil, "user.avatar.delete", "user", &p.UserID, nil)
	w.WriteHeader(http.StatusNoContent)
}
