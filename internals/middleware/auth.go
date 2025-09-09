package middleware

import (
	"net/http"
	"pratice/internals/utils"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/context"
)

func JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := utils.VerifyJWT(tokenStr)
		if err != nil || !token.Valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		context.Set(r, "user_id", claims["user_id"])
		next.ServeHTTP(w, r)
	})
}
