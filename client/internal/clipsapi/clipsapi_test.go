package clipsapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
)

type fakeTokens struct {
	token       string
	refreshErr  error
	refreshes   int
	invalidated int
}

func (f *fakeTokens) AccessToken(context.Context) (string, error) { return f.token, nil }
func (f *fakeTokens) ForceRefresh(context.Context) error {
	f.refreshes++
	if f.refreshErr != nil {
		return f.refreshErr
	}
	f.token = "fresh"
	return nil
}
func (f *fakeTokens) Invalidate() { f.invalidated++ }

// fakeDoer answers each call with the next error in errs (nil = success)
// and records the tokens it was given.
type fakeDoer struct {
	errs   []error
	tokens []string
}

func (f *fakeDoer) Do(_ context.Context, _, _, token string, _, _ any) error {
	f.tokens = append(f.tokens, token)
	if len(f.errs) == 0 {
		return nil
	}
	err := f.errs[0]
	f.errs = f.errs[1:]
	return err
}

func unauth(code string) error { return &api.Error{Status: http.StatusUnauthorized, Code: code} }

func TestTokenExpiredRefreshesAndRetriesOnce(t *testing.T) {
	tok := &fakeTokens{token: "old"}
	d := &fakeDoer{errs: []error{unauth("token_expired"), nil}}
	if err := New(d, tok).Delete(context.Background(), "c1"); err != nil {
		t.Fatalf("err = %v", err)
	}
	if tok.refreshes != 1 || len(d.tokens) != 2 || d.tokens[1] != "fresh" || tok.invalidated != 0 {
		t.Errorf("refreshes=%d calls=%v invalidated=%d", tok.refreshes, d.tokens, tok.invalidated)
	}
}

func TestSecondRejectionEndsSession(t *testing.T) {
	tok := &fakeTokens{token: "old"}
	d := &fakeDoer{errs: []error{unauth("token_expired"), unauth("token_expired")}}
	err := New(d, tok).Delete(context.Background(), "c1")
	if !errors.Is(err, ErrSessionEnded) || tok.invalidated != 1 || len(d.tokens) != 2 {
		t.Errorf("err=%v invalidated=%d calls=%d", err, tok.invalidated, len(d.tokens))
	}
}

func TestRevokedOrInvalidTokenEndsSessionWithoutRetry(t *testing.T) {
	for _, code := range []string{"device_revoked", "invalid_token", "unauthorized"} {
		tok := &fakeTokens{token: "t"}
		d := &fakeDoer{errs: []error{unauth(code)}}
		err := New(d, tok).Delete(context.Background(), "c1")
		if !errors.Is(err, ErrSessionEnded) || tok.invalidated != 1 || tok.refreshes != 0 || len(d.tokens) != 1 {
			t.Errorf("%s: err=%v invalidated=%d refreshes=%d calls=%d", code, err, tok.invalidated, tok.refreshes, len(d.tokens))
		}
	}
}

func TestRejectedRefreshEndsSession(t *testing.T) {
	tok := &fakeTokens{token: "old", refreshErr: unauth("invalid_token")}
	d := &fakeDoer{errs: []error{unauth("token_expired")}}
	err := New(d, tok).Delete(context.Background(), "c1")
	if !errors.Is(err, ErrSessionEnded) || tok.invalidated != 1 {
		t.Errorf("err=%v invalidated=%d", err, tok.invalidated)
	}
}

func TestNetworkErrorDuringRefreshIsPassedOn(t *testing.T) {
	netErr := &api.NetworkError{Err: errors.New("down")}
	tok := &fakeTokens{token: "old", refreshErr: netErr}
	d := &fakeDoer{errs: []error{unauth("token_expired")}}
	err := New(d, tok).Delete(context.Background(), "c1")
	if !api.IsNetworkError(err) || tok.invalidated != 0 {
		t.Errorf("err=%v invalidated=%d", err, tok.invalidated)
	}
}

func TestErrorClassification(t *testing.T) {
	if !IsClientError(&api.Error{Status: 422}) || IsClientError(&api.Error{Status: 500}) ||
		IsClientError(&api.Error{Status: 401}) || IsClientError(&api.Error{Status: 429}) {
		t.Error("IsClientError misclassifies")
	}
	if !IsNotFound(&api.Error{Status: 404}) {
		t.Error("IsNotFound")
	}
}
