package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/NIRASHA3/students-api/internal/storage"
	"github.com/NIRASHA3/students-api/internal/types"
	"github.com/NIRASHA3/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {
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
		lastId, err := storage.CreateStudent(student.Name, student.Email, student.Age)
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

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract the student ID from the URL path
		id := r.PathValue("id")
		slog.Info("getting a student by id", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid student ID: %v", err)))
			return
		}
		student, err := storage.GetStudentById(intId)
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("failed to get student by id: %v", err)))
			return
		}
		response.WriteJSON(w, http.StatusOK, student)
	}
}
