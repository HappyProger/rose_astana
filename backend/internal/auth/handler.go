package auth

import (
	"net"
	"net/http"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

// refreshCookieName is the httpOnly cookie carrying the refresh token.
const refreshCookieName = "gulder_refresh"

// refreshCookiePath scopes the cookie to the auth endpoints. A cookie sent on
// every request to every route is a larger target and a needless one: only
// refresh and logout ever read it.
const refreshCookiePath = "/api/v1/auth"

type Handler struct {
	service   *Service
	validator *validator.Validator
	// secureCookies mirrors the deployment mode. Setting Secure on a plain
	// HTTP localhost origin would make the browser drop the cookie entirely,
	// so it is off outside production.
	secureCookies bool
}

func NewHandler(service *Service, v *validator.Validator, cfg *config.Config) *Handler {
	return &Handler{
		service:       service,
		validator:     v,
		secureCookies: cfg.App.Env.IsProduction(),
	}
}

// Register godoc
//
//	@Summary		Register a customer account
//	@Description	Creates a customer account and starts a session. The role is always "customer".
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RegisterRequest	true	"Registration details"
//	@Success		201		{object}	response.Envelope{data=AuthResponse}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Failure		409		{object}	response.ErrorEnvelope
//	@Router			/auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	result, err := h.service.Register(r.Context(), req, metaFromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}

	h.setRefreshCookie(w, result)
	response.Created(w, r, result.response)
}

// Login godoc
//
//	@Summary	Sign in
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		LoginRequest	true	"Credentials"
//	@Success	200		{object}	response.Envelope{data=AuthResponse}
//	@Failure	400		{object}	response.ErrorEnvelope
//	@Failure	401		{object}	response.ErrorEnvelope
//	@Router		/auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	result, err := h.service.Login(r.Context(), req, metaFromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}

	h.setRefreshCookie(w, result)
	response.OK(w, r, result.response)
}

// Refresh godoc
//
//	@Summary		Exchange the refresh cookie for a new access token
//	@Description	Reads the httpOnly refresh cookie and rotates it. No request body.
//	@Tags			auth
//	@Produce		json
//	@Success		200	{object}	response.Envelope{data=AuthResponse}
//	@Failure		401	{object}	response.ErrorEnvelope
//	@Router			/auth/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.Refresh(r.Context(), refreshTokenFromRequest(r), metaFromRequest(r))
	if err != nil {
		// The stored token is gone or unusable, so the cookie is worthless;
		// clearing it stops the client retrying with it forever.
		h.clearRefreshCookie(w)
		response.Error(w, r, err)
		return
	}

	h.setRefreshCookie(w, result)
	response.OK(w, r, result.response)
}

// Logout godoc
//
//	@Summary	Sign out of the current session
//	@Tags		auth
//	@Success	204
//	@Router		/auth/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Logout(r.Context(), refreshTokenFromRequest(r)); err != nil {
		response.Error(w, r, err)
		return
	}

	h.clearRefreshCookie(w)
	response.NoContent(w)
}

// LogoutAll godoc
//
//	@Summary	Sign out of every session on every device
//	@Tags		auth
//	@Security	BearerAuth
//	@Success	204
//	@Failure	401	{object}	response.ErrorEnvelope
//	@Router		/auth/logout-all [post]
func (h *Handler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	identity, err := authcore.MustIdentityFromContext(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.LogoutAll(r.Context(), identity.UserID); err != nil {
		response.Error(w, r, err)
		return
	}

	h.clearRefreshCookie(w)
	response.NoContent(w)
}

// Me godoc
//
//	@Summary	Get the signed-in user's profile
//	@Tags		auth
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=UserResponse}
//	@Failure	401	{object}	response.ErrorEnvelope
//	@Router		/auth/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	identity, err := authcore.MustIdentityFromContext(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}

	user, err := h.service.Me(r.Context(), identity.UserID)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, user)
}

// UpdateProfile godoc
//
//	@Summary	Update the signed-in user's name and phone
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		UpdateProfileRequest	true	"Profile"
//	@Success	200		{object}	response.Envelope{data=UserResponse}
//	@Failure	400		{object}	response.ErrorEnvelope
//	@Router		/auth/me [patch]
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	identity, err := authcore.MustIdentityFromContext(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req UpdateProfileRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	user, err := h.service.UpdateProfile(r.Context(), identity.UserID, req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, user)
}

// ChangePassword godoc
//
//	@Summary		Change password
//	@Description	Verifies the current password and revokes every existing session.
//	@Tags			auth
//	@Accept			json
//	@Security		BearerAuth
//	@Success		204
//	@Failure		400	{object}	response.ErrorEnvelope
//	@Router			/auth/password [put]
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	identity, err := authcore.MustIdentityFromContext(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req ChangePasswordRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.ChangePassword(r.Context(), identity.UserID, req); err != nil {
		response.Error(w, r, err)
		return
	}

	// Every session was just revoked, including this one.
	h.clearRefreshCookie(w)
	response.NoContent(w)
}

func (h *Handler) setRefreshCookie(w http.ResponseWriter, result session) {
	http.SetCookie(w, &http.Cookie{
		Name:  refreshCookieName,
		Value: result.refreshToken,
		Path:  refreshCookiePath,
		// Unreadable from JavaScript, so an XSS on the storefront cannot
		// exfiltrate a long-lived credential.
		HttpOnly: true,
		Secure:   h.secureCookies,
		// Lax stops the cookie riding along on a cross-site POST, which is
		// what would otherwise make the refresh endpoint CSRF-able.
		SameSite: http.SameSiteLaxMode,
		Expires:  result.refreshExpires,
	})
}

func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func refreshTokenFromRequest(r *http.Request) string {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// metaFromRequest records the client's user agent and address against the
// session, so a user can recognise an unfamiliar device in their account.
func metaFromRequest(r *http.Request) requestMeta {
	return requestMeta{
		UserAgent: truncate(r.UserAgent(), 400),
		IP:        clientIP(r),
	}
}

// clientIP prefers the address chi's RealIP middleware resolved from the
// proxy headers, falling back to the socket peer.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit]
}
