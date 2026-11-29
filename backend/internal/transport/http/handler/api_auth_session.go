package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"findus/backend/internal/domain"
	"findus/backend/internal/transport/http/middleware"
)

type apiUser struct {
	ID         string    `json:"id"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	IsActive   bool      `json:"is_active"`
	Theme      string    `json:"theme"`
	Nav        string    `json:"nav"`
	AvatarPath *string   `json:"avatar_path,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	GroupIDs   []string  `json:"group_ids,omitempty"`
}

func apiUserFrom(u *domain.User) apiUser {
	if u == nil {
		return apiUser{}
	}
	return apiUser{
		ID: u.ID, Username: u.Username, Email: u.Email,
		Role: string(u.Role), IsActive: u.IsActive,
		Theme:      domain.NormalizeUITheme(u.UITheme),
		Nav:        domain.NormalizeUINav(u.UINav),
		AvatarPath: u.AvatarPath,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
	}
}

// APIMe returns the current session user or 401.
func (s *Server) APIMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u, ok := middleware.User(ctx)
	if !ok {
		s.writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if fresh, err := s.Users.GetByID(ctx, u.ID); err == nil {
		u = fresh
	}
	permStrs := make([]string, 0)
	apiGroups := make([]map[string]string, 0)
	if u.Role.IsAdmin() {
		for _, p := range domain.AllPermissions() {
			permStrs = append(permStrs, string(p))
		}
	} else if s.Groups != nil {
		if perms, err := s.Groups.EffectivePermissions(ctx, u.ID); err == nil {
			for _, p := range perms {
				permStrs = append(permStrs, string(p))
			}
		}
		if gs, err := s.Groups.ListGroupsForUser(ctx, u.ID); err == nil {
			for _, g := range gs {
				apiGroups = append(apiGroups, map[string]string{"id": g.ID, "name": g.Name})
			}
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"user":        apiUserFrom(u),
		"permissions": permStrs,
		"groups":      apiGroups,
	})
}

type apiBootstrap struct {
	UserCount        int64  `json:"user_count"`
	RegistrationMode string `json:"registration_mode"`
	HasMode          bool   `json:"has_registration_mode"`
}

// APIBootstrap exposes registration-related flags for the register page (no auth required).
func (s *Server) APIBootstrap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	n, err := s.Users.Count(ctx)
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "server error")
		return
	}
	mode, hasMode, _ := s.AuthSettingsMode(ctx)
	out := apiBootstrap{UserCount: n, HasMode: hasMode}
	if hasMode {
		out.RegistrationMode = string(mode)
	}
	s.writeJSON(w, http.StatusOK, out)
}

// APIAuthUsernameAvailable returns whether a username is free (public; for register form UX).
func (s *Server) APIAuthUsernameAvailable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.limits.allow("username:"+s.clientIP(r), 60, time.Minute) {
		s.tooManyRequests(w)
		return
	}
	// With registration closed there is nobody to help, so do not tell which accounts exist.
	if n, err := s.Users.Count(r.Context()); err == nil && n > 0 {
		if mode, ok, _ := s.AuthSettingsMode(r.Context()); !ok || mode == domain.RegistrationAdminOnly {
			s.writeJSON(w, http.StatusOK, map[string]any{"available": true})
			return
		}
	}
	u := strings.TrimSpace(r.URL.Query().Get("username"))
	if u == "" {
		s.writeJSON(w, http.StatusOK, map[string]any{"available": false, "reason": "invalid_length"})
		return
	}
	ok, reason, err := s.Auth.UsernameAvailable(r.Context(), u)
	if err != nil {
		s.Log.Error("username-available", "err", err)
		s.writeJSONError(w, http.StatusInternalServerError, "server error")
		return
	}
	out := map[string]any{"available": ok}
	if !ok && reason != "" {
		out["reason"] = reason
	}
	s.writeJSON(w, http.StatusOK, out)
}

type apiLoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Next     string `json:"next"`
}

// APIAuthLogin sets session cookie; JSON body.
func (s *Server) APIAuthLogin(w http.ResponseWriter, r *http.Request) {
	var req apiLoginReq
	if err := readJSON(r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	// The per-name limit is looser: it slows guessing from many addresses without letting a single
	// client lock somebody out.
	ipKey := "login-ip:" + s.clientIP(r)
	name := strings.ToLower(strings.TrimSpace(req.Username))
	nameKey := "login-name:" + name[:min(len(name), 256)] // bounded: it is kept in memory
	if !s.limits.allow(ipKey, 10, 15*time.Minute) || !s.limits.allow(nameKey, 50, 15*time.Minute) {
		s.tooManyRequests(w)
		return
	}
	u, err := s.Auth.Login(r.Context(), strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthorized) {
			s.writeJSONError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		s.Log.Error("login", "err", err)
		s.writeJSONError(w, http.StatusInternalServerError, "server error")
		return
	}
	s.limits.refund(ipKey)
	s.limits.refund(nameKey)
	if err := middleware.IssueSessionCookie(w, s.JWTSecret, u, s.Config.CookieSecure); err != nil {
		s.Log.Error("issue cookie", "err", err)
		s.writeJSONError(w, http.StatusInternalServerError, "server error")
		return
	}
	next := strings.TrimSpace(req.Next)
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		next = "/"
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"next": next})
}

// APIAuthLogout ends all sessions of the user (auth required by mux): a copied token must not outlive the logout.
func (s *Server) APIAuthLogout(w http.ResponseWriter, r *http.Request) {
	if u, ok := middleware.User(r.Context()); ok {
		if _, err := s.Users.BumpSessionVersion(r.Context(), u.ID); err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	middleware.ClearSessionCookie(w, s.Config.CookieSecure)
	s.writeJSON(w, http.StatusOK, map[string]string{"next": "/login"})
}

type apiRegisterReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Invite   string `json:"invite"`
}

// APIAuthRegister creates account and session when allowed.
func (s *Server) APIAuthRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req apiRegisterReq
	if err := readJSON(r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !s.limits.allow("register-ip:"+s.clientIP(r), 10, time.Hour) {
		s.tooManyRequests(w)
		return
	}
	u, err := s.Auth.Register(ctx, req.Username, req.Email, req.Password, strings.TrimSpace(req.Invite))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrRegistrationClosed):
			s.writeJSONError(w, http.StatusForbidden, "Registration is closed.")
		case errors.Is(err, domain.ErrInvalidSetupToken):
			s.writeJSONError(w, http.StatusForbidden, "Invalid or missing setup token. You find it in the server log.")
		case errors.Is(err, domain.ErrInvalidInvite):
			s.writeJSONError(w, http.StatusForbidden, "Invalid or expired invite.")
		case errors.Is(err, domain.ErrConflict):
			msg := err.Error()
			switch {
			case strings.Contains(msg, "username"):
				s.writeJSONError(w, http.StatusConflict, "That username is already taken.")
			case strings.Contains(msg, "email"):
				s.writeJSONError(w, http.StatusConflict, "That email is already registered.")
			default:
				s.writeJSONError(w, http.StatusConflict, "That username or email is already in use.")
			}
		default:
			if errors.Is(err, domain.ErrValidation) {
				s.writeJSONError(w, http.StatusBadRequest, err.Error())
				return
			}
			s.Log.Error("register", "err", err)
			s.writeJSONError(w, http.StatusInternalServerError, "Could not register.")
		}
		return
	}
	if err := middleware.IssueSessionCookie(w, s.JWTSecret, u, s.Config.CookieSecure); err != nil {
		s.Log.Error("issue cookie", "err", err)
		s.writeJSONError(w, http.StatusInternalServerError, "server error")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"next": "/"})
}

// APIAuthInvite tells the registration page who invited the visitor. Public; any token that is not an open invite
// answers {"valid":false}.
func (s *Server) APIAuthInvite(w http.ResponseWriter, r *http.Request) {
	if !s.limits.allow("invite-ip:"+s.clientIP(r), 60, time.Hour) {
		s.tooManyRequests(w)
		return
	}
	info, err := s.Auth.LookupInvite(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		s.Log.Error("invite lookup", "err", err)
		s.writeJSONError(w, http.StatusInternalServerError, "server error")
		return
	}
	s.writeJSON(w, http.StatusOK, info)
}
