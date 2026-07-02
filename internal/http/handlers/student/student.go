package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	store "github.com/NIRASHA3/students-api/internal/storage"
	"github.com/NIRASHA3/students-api/internal/types"
	"github.com/NIRASHA3/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

const invalidStudentIDError = "invalid student ID: %v"

func New(repo store.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var student types.Student
		slog.Info("Creating a Student")

		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("request body is empty")))
			return
		}

		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid request body: %v", err)))
			return
		}

		// validate request
		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJSON(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		// create student
		lastId, err := repo.CreateStudent(student.Name, student.Email, student.Age)
		slog.Info("User created successfully", slog.String("userId", fmt.Sprintf("%d", lastId)))
		if err != nil {
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to create student: %v", err)))
			return
		}

		response.WriteJSON(w, http.StatusCreated, map[string]int64{
			"id": lastId,
		})
	}
}

func GetById(repo store.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract the student ID from the URL path
		id := r.PathValue("id")
		slog.Info("getting a student by id", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf(invalidStudentIDError, err)))
			return
		}
		student, err := repo.GetStudentById(intId)
		if err != nil {
			if errors.Is(err, store.ErrStudentNotFound) {
				response.WriteJSON(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to get student by id: %v", err)))
			return
		}
		response.WriteJSON(w, http.StatusOK, student)
	}
}

func GetList(repo store.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("getting a list of students")

		students, err := repo.GetStudentList()
		if err != nil {
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to get student list: %v", err)))
			return
		}
		response.WriteJSON(w, http.StatusOK, students)

	}
}

func Update(repo store.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract the student ID from the URL path
		id := r.PathValue("id")
		slog.Info("updating a student by id", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf(invalidStudentIDError, err)))
			return
		}

		var student types.Student
		err = json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("request body is empty")))
			return
		}
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid request body: %v", err)))
			return
		}

		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJSON(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		updatedStudent, err := repo.UpdateStudent(intId, student.Name, student.Email, student.Age)
		if err != nil {
			if errors.Is(err, store.ErrStudentNotFound) {
				response.WriteJSON(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to update student: %v", err)))
			return
		}

		response.WriteJSON(w, http.StatusOK, updatedStudent)

	}
}
func Delete(repo store.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract the student ID from the URL path
		id := r.PathValue("id")
		slog.Info("deleting a student by id", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf(invalidStudentIDError, err)))
			return
		}

		if err := repo.DeleteStudent(intId); err != nil {
			if errors.Is(err, store.ErrStudentNotFound) {
				response.WriteJSON(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to delete student: %v", err)))
			return
		}

		response.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	}
}
