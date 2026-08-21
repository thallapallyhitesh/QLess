package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenrateJWT(adminID int64, secretkey string) (string, error) {

	claims:=jwt.MapClaims{
		"admin_id":adminID,
		"exp":time.Now().Add(24 * time.Hour).Unix(),
	}

	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)

	return token.SignedString([]byte(secretkey))
}

func ValidateJWT(tokenString string, secretkey string) (*jwt.Token, error) {

	return jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(secretkey), nil
	})
}