package Postgresql

import (
	"database/sql"
	"fmt"
	"log"

	// "net/http"

	"github.com/Mohassan521/students-api/internal/config"
	"github.com/Mohassan521/students-api/internal/types"
	Hashing "github.com/Mohassan521/students-api/internal/utils/hashing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostGreSQL struct {
	Db *sql.DB
}

func UsersDB(cfg *config.Config) (*PostGreSQL, error) {
	db, err := sql.Open("pgx", cfg.Postgresql)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		fmt.Println("Connecting to:", cfg.Postgresql)
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users(user_id SERIAL PRIMARY KEY, 
		user_email TEXT,
		password TEXT
	)`)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &PostGreSQL{
		Db: db,
	}, nil
}

func NewDB(cfg *config.Config) (*PostGreSQL, error) {

	db, err := sql.Open("pgx", cfg.Postgresql)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		fmt.Println("Connecting to:", cfg.Postgresql)
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS studentHealthRecord (
            id SERIAL PRIMARY KEY,                   -- Auto-incrementing ID
            name TEXT,                               -- Student name
            age INTEGER,                             -- Age
            gender TEXT,                             -- Gender
            class TEXT,                              -- Class
            blood_group TEXT,                        -- Blood group (e.g., A+, B-)
            weight REAL,                             -- Weight in kg
            height REAL,                             -- Height in cm or m
            polio TEXT,                              -- Polio vaccination status (Yes/No)
            covid TEXT,                              -- COVID vaccination status (Yes/No)
            last_checkup DATE,                       -- Date of last medical checkup
            remarks TEXT                             -- Additional health remarks
        )
    `)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &PostGreSQL{
		Db: db,
	}, nil
}

func (s *PostGreSQL) CreateStudentHealthRecord(Name string,
	Age int, Gender string, Class string,
	Blood_group string, Weight float32,
	Height float32,
	VaccinationStatus types.VaccinationStatus,
	Last_checkup_date string,
	Remarks string,

) (int64, error) {

	stmt, err := s.Db.Prepare(`INSERT INTO studentHealthRecord (Name, Age, Gender, Class, Blood_group, Weight, Height, Polio, Covid, Last_checkup, Remarks ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`)

	if err != nil {
		log.Println("Prepare failed:", err)

		return 0, err
	}
	defer stmt.Close()

	var lastId int64

	err = stmt.QueryRow(Name, Age, Gender, Class, Blood_group, Weight, Height,
		VaccinationStatus.Polio, VaccinationStatus.Covid,
		Last_checkup_date, Remarks).Scan(&lastId)

	if err != nil {
		log.Println("Execution failed:", err)
		return 0, err
	}

	// Successfully inserted and got the returned ID
	return lastId, nil

}

func (s *PostGreSQL) CreateUsers(Email string, Password string) (int64, error) {
	hashedPassword, err := Hashing.HashPassword(Password)
	if err != nil {
		return 0, err
	}

	stmt, err := s.Db.Prepare("INSERT INTO users (user_email, password) VALUES ($1,$2) RETURNING user_id")
	if err != nil {
		log.Println("Prepare failed:", err)

		return 0, err
	}

	defer stmt.Close()

	var lastId int64
	err = stmt.QueryRow(Email, hashedPassword).Scan(&lastId)

	if err != nil {
		log.Println("Execution failed", err)
		return 0, err
	}

	// lastId, err := res.LastInsertId()
	// if err != nil {
	// 	log.Println("last id getting failed")
	// 	return 0, err
	// }

	return lastId, nil
}

func (s *PostGreSQL) GetStudentRecordById(id int64) (types.StudentRecord, error) {
	var polio, covid string
	stmt, err := s.Db.Prepare("SELECT * FROM studentHealthRecord WHERE id = $1 ")

	if err != nil {
		log.Println("Select query failed:", err)
		return types.StudentRecord{}, err
	}

	defer stmt.Close()

	var studentRecord types.StudentRecord
	studentRecord.VaccinationStatus.Polio = polio
	studentRecord.VaccinationStatus.Covid = covid

	err = stmt.QueryRow(id).Scan(&studentRecord.Id, &studentRecord.Name, &studentRecord.Age, &studentRecord.Gender, &studentRecord.Class, &studentRecord.Blood_group, &studentRecord.Weight, &studentRecord.Height_in_cm, &studentRecord.VaccinationStatus.Polio, &studentRecord.VaccinationStatus.Covid, &studentRecord.Last_checkup_date, &studentRecord.Remarks)

	if err != nil {
		log.Println("query row failed:", err)
		if err == sql.ErrNoRows {
			return types.StudentRecord{}, fmt.Errorf("no health record found with this ID %d", id)
		}

		return types.StudentRecord{}, fmt.Errorf("query error: %w", err)
	}

	return studentRecord, nil

}

func (s *PostGreSQL) GetStudentByEmail(email string) (types.UsersDB, error) {
	stmt, err := s.Db.Prepare("SELECT * FROM users WHERE user_email = $1")

	if err != nil {
		log.Println("Select query failed:", err)
		return types.UsersDB{}, err
	}

	defer stmt.Close()

	var usersDB types.UsersDB

	err = stmt.QueryRow(email).Scan(&usersDB.Id, &usersDB.Email, &usersDB.Password)

	if err != nil {
		log.Println("query row failed:", err)
		// response.WriteJson(w, http.StatusUnauthorized, response.Response("", err.Error()))
		if err == sql.ErrNoRows {
			return types.UsersDB{}, fmt.Errorf("no student found with this email %s", email)
		}

		return types.UsersDB{}, fmt.Errorf("query error: %w", err)
	}

	return usersDB, nil
}
