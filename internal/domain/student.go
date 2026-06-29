package domain

type Student struct {
	ID   int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"type:varchar(255);not null" json:"name"`
	// Score int    `gorm:"not null" json:"score"`
}

type Score struct {
	ID        int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	StudentID int64 `gorm:"not null" json:"student_id"`
	SubjectID int64 `gorm:"not null" json:"subject_id"`
	Score     int64 `gorm:"not null" json:"score"`
}

type StudentRepository interface {
	Store(student *Student) error
	FindAll() ([]Student, error)
	FindByID(id int64) (*Student, error)
	DeleteByID(id int64) error
}

type StudentService interface {
	RegisterStudent(student *Student) error
	GetAll() ([]Student, error)
	GetByID(id int64) (*Student, error)
	DeleteByID(id int64) error
}
