package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"pratice/internals/models"
	"pratice/internals/repositories"
	"pratice/internals/response"

	"github.com/gorilla/context"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Repository instance (MongoDB implementation)
var studentRepo models.StudentRepository = repositories.NewMongoStudentRepo()

// GET student by ID (URL param)
func GetById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := context.Get(r, "user_id").(string) // Middleware se milta hai
	fmt.Println("Logged-in user ID:", userID)

	vars := mux.Vars(r)
	idStr := vars["id"]
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid ID parameter", err)
		return
	}

	student, err := studentRepo.GetByID(objID)
	if err != nil {
		response.ErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Student with ID %s not found", objID.Hex()), err)
		return
	}

	response.SendResponse(w, http.StatusOK, student, "Student fetched successfully")
}

// GET all students
func GetAllStudents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := context.Get(r, "user_id").(string)
	fmt.Println("Logged-in user ID:", userID)
	

	students, err := studentRepo.GetAll()
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to fetch students", err)
		return
	}

	response.SendResponse(w, http.StatusOK, students, "Students fetched successfully")
}

// CREATE new student
func CreateStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := context.Get(r, "user_id").(string)
	fmt.Println("Logged-in user ID:", userID)

	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Optional: Associate student with logged-in user
	student.UserID = userID

	createdStudent, err := studentRepo.Create(&student)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to create student", err)
		return
	}

	response.SendResponse(w, http.StatusCreated, createdStudent, "Student created successfully")
}

// UPDATE existing student
func UpdateStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := context.Get(r, "user_id").(string)
	fmt.Println("Logged-in user ID:", userID)

	vars := mux.Vars(r)
	id := vars["id"]

	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	updatedStudent, err := studentRepo.Update(id, &student)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to update student", err)
		return
	}

	response.SendResponse(w, http.StatusOK, updatedStudent, "Student updated successfully")
}

// DELETE student by ID
func DeleteStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := context.Get(r, "user_id").(string)
	fmt.Println("Logged-in user ID:", userID)

	vars := mux.Vars(r)
	idStr := vars["id"]

	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid ID parameter", err)
		return
	}

	deleted, err := studentRepo.Delete(objID)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to delete student", err)
		return
	}

	if deleted {
		response.SendResponse(w, http.StatusOK, nil, fmt.Sprintf("Student with ID %s deleted successfully", idStr))
	}
}
