package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secretKey = "supersecrate"

func GenerateToken(email string, userId int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":  email,
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 2).Unix(),
	})

	// 	// Now sign the token using the secret key
	// 	signedToken, err := token.SignedString([]byte(secretKey))
	// 	if err != nil {
	// 		return "", err
	// 	}
	// 	return signedToken, nil
	// }
	// both we can do
	return token.SignedString([]byte(secretKey))
}

func VerifyToken(token string) (int64, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)

		if !ok {
			return nil, errors.New("unexpected signed method")
		}
		return []byte(secretKey), nil
	})
	if err != nil {
		return 0, errors.New("could not parsed token")
	}

	tokenIsValid := parsedToken.Valid
	if !tokenIsValid {
		return 0, errors.New("invalid token")
	}

	// this is for how to extract token values

	claims, ok := parsedToken.Claims.(jwt.MapClaims) // .(jwt.Mapclaims) here is for type checking .() used for type checking
	if !ok {
		return 0, errors.New("invalid token claims")
	}

	// email:=claims["email"].(string)
	userId := int64(claims["userId"].(float64))

	return userId, nil
}
