package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserData struct {
	UserCode    string      `json:"user_code"`
	ProgramID   string      `json:"program_id"`
	UserName    string      `json:"user_name"`
	Department  string      `json:"department"`
	PayorCode   string      `json:"payor_code"`
	AccessLevel string      `json:"access_level"`
	CorpCode    interface{} `json:"corp_code"`
	Flag        int         `json:"flag"`
}

type JWTCustomClaims struct {
	Data UserData `json:"data"`
	jwt.RegisteredClaims
}

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
				// 1. Ambil secret key dari environment.
		jwtSecret := os.Getenv("JWT_SECRET")
		if jwtSecret == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "JWT secret key tidak dikonfigurasi"})
			c.Abort()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format, must be Bearer token"})
			c.Abort()
			return
		}

		// 4. Parse dan validasi token.
		claims := &JWTCustomClaims{}
		_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(jwtSecret), nil
		}, jwt.WithIssuer(os.Getenv("JWT_ISSUER")))

		if err != nil {
			if err == jwt.ErrTokenExpired {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has expired"})
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			}
			c.Abort()
			return
		}

		c.Set("claims", claims)
		c.Next()
	}
}

func GetClaimsFromContext(c *gin.Context) *JWTCustomClaims {
	claims, exists := c.Get("claims")
	if !exists {
		return nil
	}

	customClaims, ok := claims.(*JWTCustomClaims)
	if !ok {
		return nil
	}

	return customClaims
}
