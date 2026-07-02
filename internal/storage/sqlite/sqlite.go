package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/NIRASHA3/students-api/internal/config"
	"github.com/NIRASHA3/students-api/internal/storage"
	"github.com/NIRASHA3/students-api/internal/types"
	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		age INTEGER NOT NULL
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{Db: db}, nil
}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	stat, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES(?, ?, ?)")
	if err != nil {
		return 0, err
	}

	defer stat.Close()

	result, err := stat.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId, nil

}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stat, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}
	defer stat.Close()

	var student types.Student
	err = stat.QueryRow(id).Scan(&student.ID, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("student with id %d not found", id)
		}
		return types.Student{}, fmt.Errorf("failed to get student by id: %v", err)
	}
	return student, nil
}

func (s *Sqlite) GetStudentList() ([]types.Student, error) {
	stat, err := s.Db.Prepare("SELECT id, name, email, age FROM students")
	if err != nil {
		return nil, err
	}
	defer stat.Close()

	rows, err := stat.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []types.Student
	for rows.Next() {
		var student types.Student
		err := rows.Scan(&student.ID, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

func (s *Sqlite) UpdateStudent(id int64, name string, email string, age int) (types.Student, error) {
	stat, err := s.Db.Prepare("UPDATE students SET name = ?, email = ?, age = ? WHERE id = ?")
	if err != nil {
		return types.Student{}, err
	}
	defer stat.Close()

	result, err := stat.Exec(name, email, age, id)
	if err != nil {
		return types.Student{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return types.Student{}, err
	}
	if rowsAffected == 0 {
		return types.Student{}, fmt.Errorf("%w: student with id %d not found", storage.ErrStudentNotFound, id)
	}

	return s.GetStudentById(id)
}

func (s *Sqlite) DeleteStudent(id int64) error {
	stat, err := s.Db.Prepare("DELETE FROM students WHERE id = ?")
	if err != nil {
		return err
	}
	defer stat.Close()

	result, err := stat.Exec(id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("%w: student with id %d not found", storage.ErrStudentNotFound, id)
	}

	return nil
}
