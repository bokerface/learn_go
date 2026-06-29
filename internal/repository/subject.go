package repository

import (
	"student-grading/internal/domain"

	"gorm.io/gorm"
)

type subjectRepository struct {
	db *gorm.DB
}

func NewSubjectRepository(db *gorm.DB) domain.SubjectRepository {
	return &subjectRepository{
		db: db,
	}
}

func (r *subjectRepository) Store(subject *domain.Subject) error {
	return r.db.Create(subject).Error
}

func (r *subjectRepository) FindAll() ([]domain.Subject, error) {
	var subjects []domain.Subject
	err := r.db.Find(&subjects).Error
	return subjects, err
}

func (r *subjectRepository) FindByID(id int64) (*domain.Subject, error) {
	var subject domain.Subject
	err := r.db.First(&subject, id).Error
	if err != nil {
		return nil, err
	}
	return &subject, nil
}

func (r *subjectRepository) DeleteByID(id int64) error {
	var subject domain.Subject
	err := r.db.First(&subject, id).Error
	if err != nil {
		return err
	}
	return r.db.Delete(&subject).Error
}
