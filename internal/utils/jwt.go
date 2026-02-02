package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func JwtSign(_id interface{}) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":  _id,
		"exp": time.Now().Add(5 * time.Minute).Unix(),
	})
	tokenString, err := token.SignedString([]byte(os.Getenv("ACCESS_TOKEN_SECRET")))

	return tokenString, err
}

func JwtRefresh(_id interface{}) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":  _id,
		"exp": time.Now().Add(60 * time.Minute).Unix(),
	})
	tokenString, err := token.SignedString([]byte(os.Getenv("REFRESH_TOKEN_SECRET")))

	return tokenString, err
}
