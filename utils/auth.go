package utils

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

type TokenMetadata struct {
	Expires int64
}

func GenerateNewAccessToken() (string, error) {
	secret := GetEnvVariable("JWT_SECRET_KEY")
	expireMinutesCount, err := strconv.Atoi(GetEnvVariable("JWT_SECRET_KEY_EXPIRE_MINUTES_COUNT"))
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"exp": time.Now().Add(time.Minute * time.Duration(expireMinutesCount)).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	t, err := token.SignedString([]byte(secret))

	if err != nil {
		return "", err
	}

	return t, nil
}

func CheckToken(c *fiber.Ctx) (bool, error) {
	now := time.Now().Unix()

	metadata, err := extractTokenMetadata(c)

	if err != nil {
		return false, err
	}

	if now > metadata.Expires {
		return false, errors.New("Token expired")
	}

	return true, nil
}

func extractTokenMetadata(c *fiber.Ctx) (*TokenMetadata, error) {
	token, err := verifyToken(c)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if ok && token.Valid {
		return &TokenMetadata{
			Expires: int64(claims["exp"].(float64)),
		}, nil
	}

	return nil, errors.New("Invalid token")
}

func verifyToken(c *fiber.Ctx) (*jwt.Token, error) {
	tokenString := extractToken(c)

	token, err := jwt.Parse(tokenString, jwtKeyFunc)

	if err != nil {
		return nil, err
	}

	return token, nil
}

func extractToken(c *fiber.Ctx) string {
	bearerToken := c.Get("Authorization")

	onlyToken := strings.Split(bearerToken, " ")

	if len(onlyToken) == 2 && onlyToken[0] == "Bearer" {
		return onlyToken[1]
	}

	return ""
}

func jwtKeyFunc(token *jwt.Token) (interface{}, error) {
	return []byte(GetEnvVariable("JWT_SECRET_KEY")), nil
}
