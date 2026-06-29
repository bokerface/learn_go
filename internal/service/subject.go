package service

import "student-grading/internal/domain"

type subjectService struct {
	repo domain.SubjectRepository
}

func NewSubjectService(r domain.SubjectRepository) domain.SubjectService {
	return &subjectService{repo: r}
}

func (s *subjectService) RegisterSubject(subject *domain.Subject) error {
	return s.repo.Store(subject)
}

func (s *subjectService) GetAll() ([]domain.Subject, error) {
	return s.repo.FindAll()
}

func (s *subjectService) GetByID(id int64) (*domain.Subject, error) {
	return s.repo.FindByID(id)
}

func (s *subjectService) DeleteByID(id int64) error {
	return s.repo.DeleteByID(id)
}
