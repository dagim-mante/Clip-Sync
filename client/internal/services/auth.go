package services

import (
	"context"
	"errors"
	"log"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
)

type AuthService struct {
	sess *session.Session
}

func NewAuthService(sess *session.Session) *AuthService {
	return &AuthService{sess: sess}
}

type LoginInput struct {
	ServerURL string `json:"serverUrl"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type RegisterInput struct {
	ServerURL string `json:"serverUrl"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

// AuthResult is the answer to Login, Register and Logout. Expected failures
// (wrong password, email taken, server unreachable) are data, not Go errors:
// they always carry a stable Code, a Message that is fit to show, and, for
// form validation problems, the offending Fields keyed by JSON field name.
type AuthResult struct {
	OK      bool              `json:"ok"`
	Code    string            `json:"code,omitempty"`
	Message string            `json:"message,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
	Status  session.Status    `json:"status"`
}

// Status returns the current sessions state
func (as *AuthService) Status() session.Status {
	return as.sess.Status()
}

func (as *AuthService) Login(ctx context.Context, in LoginInput) AuthResult {
	if err := as.sess.Login(ctx, in.ServerURL, in.Email, in.Password); err != nil {
		return as.failure(err)
	}
	return as.success()
}

// Logout signs out. It always succeeds locally; revoking on the server is best effort.
func (as *AuthService) Logout(ctx context.Context) AuthResult {
	as.sess.Logout(ctx)
	return as.success()
}

func (as *AuthService) Register(ctx context.Context, in RegisterInput) AuthResult {
	if err := as.sess.Register(ctx, in.ServerURL, in.Name, in.Email, in.Password); err != nil {
		return as.failure(err)
	}
	return as.success()
}

func (as *AuthService) success() AuthResult {
	return AuthResult{OK: true, Status: as.sess.Status()}
}

func (as *AuthService) failure(err error) AuthResult {
	resp := AuthResult{Status: as.sess.Status()}

	var urlErr *session.InvalidServerURLError
	var apiErr *api.Error

	switch {
	case errors.As(err, &urlErr):
		resp.Code = "invalid_server_url"
		resp.Message = urlErr.Reason
		resp.Fields = map[string]string{"serverUrl": urlErr.Reason}
	case errors.Is(err, session.ErrAlreadySignedIn):
		resp.Code = "already_signed_in"
		resp.Message = "You’re already signed in."
	case errors.As(err, &apiErr):
		resp.Code = apiErr.Code
		resp.Fields = apiErr.Fields
		resp.Message = friendlyMessage(apiErr)
	case api.IsNetworkError(err):
		resp.Code = "network_error"
		resp.Message = "Can’t reach the server. Check the address and your connection."
	default:
		log.Printf("auth: unexpected error: %v", err)
		resp.Code = "internal_error"
		resp.Message = "Something went wrong. Try again."
	}
	return resp
}

// friendlyMessage rewrites the server's terse messages for the person at the screen.
func friendlyMessage(e *api.Error) string {
	switch e.Code {
	case "invalid_credentials":
		return "Email or password is incorrect."
	case "email_taken":
		return "An account with this email already exists. Sign in instead."
	case "validation_failed":
		return "Check the fields marked below."
	case "rate_limited":
		return "Too many attempts. Wait a minute, then try again."
	case "bad_response", "not_found":
		return "This address doesn’t look like a ClipSync server."
	}
	if e.Status >= 500 {
		return "The server ran into a problem. Try again in a moment."
	}
	return e.Message
}
