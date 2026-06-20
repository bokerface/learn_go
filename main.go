package main

import (
	"log"
	"net/http"
	"student-grading/internal/domain"
	"student-grading/internal/handler"
	"student-grading/internal/repository"
	"student-grading/internal/service"
)

func main() {
	// Initialize database in domain layer
	db, err := domain.InitDB()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Create repository, service and handler for student module
	studentRepo := repository.NewStudentRepository(db)
	studentServ := service.NewStudentService(studentRepo)
	studentHandler := handler.NewStudentHandler(studentServ)

	// Route
	http.HandleFunc("/api/student", studentHandler.HandleStoreScore)
	http.HandleFunc("/api/students", studentHandler.HandleFindAll)

	log.Println("Application is running on port 8081")
	log.Fatal(http.ListenAndServe(":8081", nil))

}
