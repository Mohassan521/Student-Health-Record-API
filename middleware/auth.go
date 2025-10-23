package middleware

import (
	"context"
	// "log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/Mohassan521/students-api/internal/types"
	"github.com/Mohassan521/students-api/internal/utils/response"

	// "github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
)

var JwtKey = []byte(os.Getenv("JWT_SECRET"))

func JWTAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// var users types.UsersDB

		// 1. Get the 'Authorization' header from the request
		authHeader := r.Header.Get("Authorization")

		// 2. check if the header is missing or doesnt follow the format
		if authHeader == "" || !strings.HasPrefix(authHeader, "") {
			// http.Error(w, "Missing or invalid Authorization header", http.StatusUnauthorized)
			response.WriteJson(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
			return
		}

		// 3. Create an empty claims object to store decoded JWT info
		claims := &types.Claims{}

		// 4. Parse token and validate it using your JWT secret key
		token, err := jwt.ParseWithClaims(authHeader, claims, func(token *jwt.Token) (interface{}, error) {
			return JwtKey, nil
		})

		if err != nil || !token.Valid {
			// http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			// response.WriteJson(w, http.StatusUnauthorized, "Invalid or expired token")
			// validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.TokenValidationErrors("Invalid or Expired Token"))
			return
		}

		// 5.Add user ID to context so it can be accessed in the handler
		ctx := context.WithValue(r.Context(), "user_id", claims.ID)

		//6. Call the actual handler, but with the new context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
