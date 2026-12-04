package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	DeviceID string `json:"did"`
	jwt.RegisteredClaims
}

const issuer = "clipsync"

// short-lived JWT; Subject = user id, "did" = device id
func (s *Service) IssueAccess(userId, deviceId uuid.UUID) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(s.opts.AccessTTL)

	claims := &Claims{
		DeviceID: deviceId.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userId.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.opts.Secret)
	return token, expiresAt, err
}

func (s *Service) ParseAccess(raw string) (authctx.Principal, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims,
		func(*jwt.Token) (any, error) { return s.opts.Secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), // pin the algorithm
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return authctx.Principal{}, apperr.ErrTokenExpired
		}
		return authctx.Principal{}, apperr.ErrInvalidToken
	}
	uid, e1 := uuid.Parse(claims.Subject)
	did, e2 := uuid.Parse(claims.DeviceID)
	if e1 != nil || e2 != nil {
		return authctx.Principal{}, apperr.ErrInvalidToken
	}
	return authctx.Principal{UserID: uid, DeviceID: did}, nil
}

// wire format: "<uuid>.<base64url secret>"; only SHA-256(secret) is stored in the DB
func newRefreshToken() (id uuid.UUID, wire string, hash []byte) {
	id = uuid.New()
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil { // crypto/rand
		panic(err) // an unusable system RNG is unrecoverable
	}
	s := base64.RawURLEncoding.EncodeToString(secret)
	sum := sha256.Sum256([]byte(s))
	return id, id.String() + "." + s, sum[:]
}

func parseRefreshToken(wire string) (uuid.UUID, string, bool) {
	idx, secret, ok := strings.Cut(wire, ".")
	if !ok || secret == "" {
		return uuid.Nil, "", false
	}
	id, err := uuid.Parse(idx)
	return id, secret, err == nil
}

func secretMatches(stored []byte, secret string) bool {
	sum := sha256.Sum256([]byte(secret))
	return subtle.ConstantTimeCompare(stored, sum[:]) == 1
}
