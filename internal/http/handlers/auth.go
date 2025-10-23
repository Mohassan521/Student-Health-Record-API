package auth

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Mohassan521/students-api/internal/storage"
	"github.com/Mohassan521/students-api/internal/types"
	"github.com/Mohassan521/students-api/internal/utils/hashing"
	"github.com/Mohassan521/students-api/internal/utils/response"
	"github.com/golang-jwt/jwt/v5"
)

var JwtKey = []byte(os.Getenv("JWT_SECRET"))

func LoginHandler (storage storage.Storage) http.HandlerFunc{
	return  func(w http.ResponseWriter, r *http.Request) {

		var req types.UsersDB

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.GeneralError(err)
		}

		user, err := storage.GetStudentByEmail(req.Email)
		if err != nil{
			log.Println("getting the issue in getstudentbyemail func")
			response.WriteJson(w, http.StatusUnauthorized, err)
			return
		}

		if !Hashing.CheckBeforeLogin(req.Password, user.Password) {
			log.Println("password mismatch")
			response.WriteJson(w, http.StatusUnauthorized, "invalid credentials")
			return
		}

		// strconv.ParseInt(user.Id, 10, 64)

		str := strconv.FormatInt(user.Id, 10)

		claims := jwt.RegisteredClaims{
			ID: str ,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString(JwtKey)
		if err != nil {
			// http.Error(w, "Could not create token", http.StatusInternalServerError)
			log.Println("getting the issue in newwithclaims func")
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"token": tokenString,
		})
	}
}