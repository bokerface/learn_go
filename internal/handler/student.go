package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"student-grading/internal/domain"
)

type StudentHandler struct {
	Service domain.StudentService
}

func NewStudentHandler(service domain.StudentService) *StudentHandler {
	return &StudentHandler{Service: service}
}

func (h *StudentHandler) HandleStoreScore(w http.ResponseWriter, r *http.Request) {
	var student domain.Student
	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// if student.Name == "" || student.Score < 0 || student.Score > 100 {
	// 	http.Error(w, "Invalid student data", http.StatusBadRequest)
	// 	return
	// }

	err = h.Service.RegisterStudent(&student)
	if err != nil {
		http.Error(w, "Failed to save student", http.StatusInternalServerError)
		return
	}

	// fmt.Printf("Success %s dengan nilai %d\n", student.Name, student.Score)
	fmt.Printf("Success %s dengan nilai %d\n", student.Name)
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("received by backend"))
}

func (h *StudentHandler) HandleFindAll(w http.ResponseWriter, r *http.Request) {
	students, err := h.Service.GetAll()

	if err != nil {
		http.Error(w, fmt.Sprintf("Failed fetching students data : %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

func (h *StudentHandler) HandleFindByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	student, err := h.Service.GetByID(id)
	if err != nil {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}
