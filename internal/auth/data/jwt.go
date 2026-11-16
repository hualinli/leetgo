package data

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWT struct{ key []byte }

func NewJWT(secret string) (*JWT, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must contain at least 32 bytes")
	}
	return &JWT{key: []byte(secret)}, nil
}
func (j *JWT) Sign(user string, ttl time.Duration) (string, time.Time, error) {
	now := time.Now()
	expires := now.Add(ttl)
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: user, Issuer: "leetgo", Audience: jwt.ClaimStrings{"leetgo-api"}, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expires)})
	s, err := t.SignedString(j.key)
	return s, expires, err
}
func (j *JWT) Verify(raw string) (string, error) {
	claims := new(jwt.RegisteredClaims)
	t, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) { return j.key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("leetgo"), jwt.WithAudience("leetgo-api"), jwt.WithExpirationRequired())
	if err != nil {
		return "", err
	}
	if !t.Valid || claims.Subject == "" {
		return "", errors.New("invalid token")
	}
	return claims.Subject, nil
}
