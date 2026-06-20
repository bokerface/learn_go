package repository

import (
	"student-grading/internal/domain"

	"gorm.io/gorm"
)

type studentRepository struct {
	db *gorm.DB
}

func NewStudentRepository(db *gorm.DB) domain.StudentRepository {
	return &studentRepository{
		db: db,
	}
}

func (r *studentRepository) Store(student *domain.Student) error {
	return r.db.Create(student).Error
}

func (r *studentRepository) FindAll() ([]domain.Student, error) {
	var students []domain.Student
	err := r.db.Find(&students).Error
	return students, err
}

func (r *studentRepository) FindByID(id int64) (*domain.Student, error) {
	var student domain.Student
	err := r.db.First(&student, id).Error
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *studentRepository) DeleteByID(id int64) error {
	var student domain.Student
	err := r.db.First(&student, id).Error
	if err != nil {
		return err
	}

	return r.db.Delete(&student).Error
}
