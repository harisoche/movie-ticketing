package jwt

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID    int64
	SessionID uuid.UUID
	ExpiresAt time.Time
	IssuedAt  time.Time
}

type Service interface {
	Generate(userID int64, sessionID uuid.UUID, ttl time.Duration) (string, time.Time, error)
	Parse(token string) (*Claims, error)
}

type service struct {
	secret []byte
	issuer string
}

func NewService(secret, issuer string) Service {
	return &service{secret: []byte(secret), issuer: issuer}
}

func (s *service) Generate(userID int64, sessionID uuid.UUID, ttl time.Duration) (string, time.Time, error) {
	now := time.Now().UTC()
	exp := now.Add(ttl)

	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(userID, 10),
		"jti": sessionID.String(),
		"iss": s.issuer,
		"iat": now.Unix(),
		"exp": exp.Unix(),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, exp, nil
}

func (s *service) Parse(tokenString string) (*Claims, error) {
	parsed, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	}, jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}

	mc, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid token")
	}

	subStr, _ := mc["sub"].(string)
	userID, err := strconv.ParseInt(subStr, 10, 64)
	if err != nil {
		return nil, errors.New("invalid sub claim")
	}

	jtiStr, _ := mc["jti"].(string)
	sessionID, err := uuid.Parse(jtiStr)
	if err != nil {
		return nil, errors.New("invalid jti claim")
	}

	expFloat, _ := mc["exp"].(float64)
	iatFloat, _ := mc["iat"].(float64)

	return &Claims{
		UserID:    userID,
		SessionID: sessionID,
		ExpiresAt: time.Unix(int64(expFloat), 0).UTC(),
		IssuedAt:  time.Unix(int64(iatFloat), 0).UTC(),
	}, nil
}
