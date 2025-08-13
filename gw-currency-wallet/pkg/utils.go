package pkg

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func NewToken(userID int64, secret string, ttl time.Duration) (string, error) {
	cl := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(ttl).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, cl)
	return t.SignedString([]byte(secret))
}

func ParseToken(tok, secret string) (int64, error) {
	p, err := jwt.Parse(tok, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil || !p.Valid {
		return 0, err
	}
	claims := p.Claims.(jwt.MapClaims)
	return int64(claims["sub"].(float64)), nil
}
