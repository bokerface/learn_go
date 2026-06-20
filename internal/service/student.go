package service

import "student-grading/internal/domain"

type studentService struct {
	repo domain.StudentRepository
}

func NewStudentService(r domain.StudentRepository) domain.StudentService {
	return &studentService{repo: r}
}

func (s *studentService) RegisterStudent(student *domain.Student) error {
	return s.repo.Store(student)
}

func (s *studentService) GetAll() ([]domain.Student, error) {
	return s.repo.FindAll()
}

func (s *studentService) GetByID(id int64) (*domain.Student, error) {
	return s.repo.FindByID(id)
}

func (s *studentService) DeleteByID(id int64) error {
	return s.repo.DeleteByID(id)
}
