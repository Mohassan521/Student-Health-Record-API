package sqlite

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/Mohassan521/students-api/internal/config"
	"github.com/Mohassan521/students-api/internal/types"
	// "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/mattn/go-sqlite3"
)



type Sqlite struct {
	Db *sql.DB
}



func UsersTable (cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite3", cfg.StoragePath)

	if err != nil {
		return nil, err
	}

	_ , err = db.Exec(`CREATE TABLE IF NOT EXISTS users(user_id INTEGER PRIMARY KEY AUTOINCREMENT, 
		user_email TEXT,
		password TEXT
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil


}


func New(cfg *config.Config) (*Sqlite, error) {

	db, err := sql.Open("sqlite3", cfg.StoragePath)

	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS studentHealthRecord(
		Id INTEGER PRIMARY KEY AUTOINCREMENT,
		Name TEXT,
		Age INTEGER,
		Gender TEXT,
		Class TEXT,
		Blood_group TEXT,
		Weight REAL,
		Height REAL,
		Polio TEXT,
		Covid TEXT,
		Last_checkup TEXT,
		Remarks TEXT
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil

}

func (s *Sqlite) CreateUsers (Email string, Password string) (int64, error) {

	stmt, err := s.Db.Prepare("INSERT INTO users (user_email, password) VALUES (?,?)")
	if err != nil {
		log.Println("Prepare failed:", err)

		return 0, err
	}

	defer stmt.Close()

	res, err := stmt.Exec(Email, Password)

	if err != nil{
		log.Println("Execution failed", err)
		return 0, err
	}

	lastId, err := res.LastInsertId()
	if err != nil {
		log.Println("last id getting failed")
		return 0, err
	}

	return lastId, nil

}

func (s *Sqlite) CreateStudentHealthRecord(Name string,
	Age int, Gender string, Class string,
	Blood_group string, Weight float32,
	Height float32,
	VaccinationStatus types.VaccinationStatus,
	Last_checkup_date string,
	Remarks string,
) (int64, error) {

	// inserting data in table

	stmt, err := s.Db.Prepare("INSERT INTO studentHealthRecord (Name, Age, Gender, Class, Blood_group, Weight, Height, Polio, Covid, Last_checkup, Remarks ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)")

	if err != nil {
		log.Println("Prepare failed:", err)

		return 0, err
	}

	defer stmt.Close()

	result, err := stmt.Exec(Name, Age, Gender, Class, Blood_group, Weight, Height, VaccinationStatus.Covid, VaccinationStatus.Polio, Last_checkup_date, Remarks)
	if err != nil {
		log.Println("Execution failed:", err)

		return 0, err
	}

	// we are using this LastInsertId to return the ID of newly inserted data, it can be used to return to frontend or for any other purpose
	lastId, err := result.LastInsertId()
	if err != nil {
		log.Println("Last ID return failed:", err)

		return 0, err
	}

	return lastId, nil
}

func (s *Sqlite) GetStudentRecordById(id int64) (types.StudentRecord, error) {
	stmt, err := s.Db.Prepare("SELECT * FROM studentHealthRecord WHERE id = ? LIMIT 1")

	if err != nil {
		log.Println("Select query failed:", err)
		return types.StudentRecord{}, err
	}

	defer stmt.Close()

	var studentRecord types.StudentRecord

	err = stmt.QueryRow(id).Scan(&studentRecord.Id, &studentRecord.Name, &studentRecord.Age, &studentRecord.Gender, &studentRecord.Class, &studentRecord.Blood_group, &studentRecord.Weight, &studentRecord.Height_in_cm, &studentRecord.VaccinationStatus.Polio,&studentRecord.VaccinationStatus.Covid, &studentRecord.Last_checkup_date, &studentRecord.Remarks)

	if err != nil {
		log.Println("query row failed:", err)
		if err == sql.ErrNoRows{
			return types.StudentRecord{}, fmt.Errorf("no health record found with this ID %d", id)
		}

		return types.StudentRecord{}, fmt.Errorf("query error: %w", err)
	}

	return studentRecord, nil

}

func (s *Sqlite) GetStudentByEmail (email string) (types.UsersDB , error){
	stmt, err := s.Db.Prepare("SELECT * FROM users WHERE user_email = ? LIMIT 1")

	if err != nil {
		log.Println("Select query failed:", err)
		return types.UsersDB{}, err
	}

	defer stmt.Close()

	var usersDB types.UsersDB

	err = stmt.QueryRow(email).Scan(&usersDB.Id, &usersDB.Email, &usersDB.Password)

	if err != nil {
		log.Println("query row failed:", err)
		if err == sql.ErrNoRows{
			return types.UsersDB{}, fmt.Errorf("no health record found with this email %s", email)
		}

		return types.UsersDB{}, fmt.Errorf("query error: %w", err)
	}

	return usersDB, nil
}


