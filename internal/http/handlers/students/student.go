package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Mohassan521/students-api/internal/storage"
	// "github.com/Mohassan521/students-api/internal/storage/sqlite"
	"github.com/Mohassan521/students-api/internal/types"
	"github.com/Mohassan521/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func CreateUsers(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Creating a Student as user")
		var user types.UsersDB

		err := json.NewDecoder(r.Body).Decode(&user)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err != nil {
			log.Println("decoding issue", err)
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation

		if err := validator.New().Struct(user); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationErrors(validateErrs))
			return
		}

		lastId, err := storage.CreateUsers(
			user.Email, user.Password,
		)

		slog.Info("user created successfully", slog.String("User id: ", fmt.Sprint(lastId)))

		if err != nil {
			log.Println("user creation issue", err)
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})

	}
}

func NewDB(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		slog.Info("Creating a student health record")
		var studentRecord types.StudentRecord

		err := json.NewDecoder(r.Body).Decode(&studentRecord)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation (by using golang request validator playground package)

		if err := validator.New().Struct(studentRecord); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationErrors(validateErrs))
			return
		}

		lastId, err := storage.CreateStudentHealthRecord(
			studentRecord.Name,
			studentRecord.Age,
			studentRecord.Gender,
			studentRecord.Class,
			studentRecord.Blood_group,
			studentRecord.Weight,
			studentRecord.Height_in_cm,
			studentRecord.VaccinationStatus,
			studentRecord.Last_checkup_date,
			studentRecord.Remarks,
		)

		slog.Info("health record created successfully", slog.String("User id: ", fmt.Sprint(lastId)))

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})

		// w.Write([]byte("Welcome to Ecommerce API"))
	}
}

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		slog.Info("Getting a student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		studentRecord, err := storage.GetStudentRecordById(intId)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, studentRecord)
	}
}

func GetByEmail(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.PathValue("email")

		slog.Info("Getting email: ", slog.String("email: ", email))

		userEmail, err := storage.GetStudentByEmail(email)

		if err != nil {
			log.Println(userEmail)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, userEmail)
	}
}
