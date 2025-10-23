package storage
import ("github.com/Mohassan521/students-api/internal/types")


type Storage interface {
	CreateStudentHealthRecord(Name string, 
		Age int, Gender string, Class string, 
		Blood_group string, Weight float32, 
		Height_in_cm float32, 
		VaccinationStatus types.VaccinationStatus,
		Last_checkup_date string,
		Remarks string,
	) (int64, error)

	GetStudentRecordById(id int64) (types.StudentRecord, error)

	CreateUsers (
		Email string,
		Password string,
	) (int64, error)

	GetStudentByEmail (email string) (types.UsersDB, error)
}