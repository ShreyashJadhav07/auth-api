package utils

import (
	"creationapi/models"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

const UserContextKey = "authenticatedUserEmail"

var jwtSecret = []byte(func() string {
	secret := os.Getenv("JWT_SECRET")
	if secret != "" {
		return secret
	}
	log.Println("Warning: JWT_SECRET not set, using default")
	return "Super_secure_default_key_that_must_be_changed_in-prod"
}())

func GenerateJWT(email string) (string, error) {
	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(models.JWTExpiration).Unix(),
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func SetAuthCookie(c *gin.Context, token string) {
	secure := os.Getenv("COOKIE_SECURE") == "true"
	sameSiteMode := http.SameSiteLaxMode
	if os.Getenv("COOKIE_SAMESITE") == "none" {
		sameSiteMode = http.SameSiteNoneMode
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "jwt",
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(models.JWTExpiration), 
		MaxAge:   int(models.JWTExpiration.Seconds()),  
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSiteMode,
	})
}

func ClearAuthCookie(c *gin.Context) {
	secure := os.Getenv("COOKIE_SECURE") == "true"
	sameSiteMode := http.SameSiteLaxMode
	if os.Getenv("COOKIE_SAMESITE") == "none" {
		sameSiteMode = http.SameSiteNoneMode
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "jwt",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSiteMode,
	})
}