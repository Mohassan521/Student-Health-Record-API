package types

import (
	// "github.com/golang-jwt/jwt"
	"github.com/golang-jwt/jwt/v5"
)

type VaccinationStatus struct {
	Polio string `validate:"required"`
	Covid string `validate:"required"`
}

type StudentRecord struct {
	Id                int64
	Name              string            `validate:"required"`
	Age               int               `validate:"required"`
	Gender            string            `validate:"required"`
	Class             string            `validate:"required"`
	Blood_group       string            `validate:"required"`
	Weight            float32           `validate:"required"`
	Height_in_cm      float32           `validate:"required"`
	VaccinationStatus VaccinationStatus `json:"VaccinationStatus" validate:"required"`
	Last_checkup_date string            `validate:"required"`
	Remarks           string            `validate:"required"`
}

type UsersDB struct {
	Id       int64
	Email    string `validate:"required"`
	Password string `validate:"required"`
}

type Claims struct {
	UserId int64 `json: user_id`
	jwt.RegisteredClaims
}