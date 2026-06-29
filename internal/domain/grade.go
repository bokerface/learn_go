package domain

type Grade struct {
	ID   int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"type:varchar(255);not null" json:"name"`
}

type Subject struct {
	ID   int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"type:varchar(255);not null" json:"name"`
}

type GradeRepository interface {
	Store(grade *Grade) error
	GetAll() ([]Grade, error)
	GetByID(id int64) (*Grade, error)
	DeleteByID(id int64) error
}

type GradeService interface {
	RegisterGrade(grade *Grade) error
	GetAll() ([]Grade, error)
	GetByID(id int64) (*Grade, error)
	DeleteByID(id int64) error
}

type SubjectRepository interface {
	Store(subject *Subject) error
	FindAll() ([]Subject, error)
	FindByID(id int64) (*Subject, error)
	DeleteByID(id int64) error
}

type SubjectService interface {
	RegisterSubject(subject *Subject) error
	GetAll() ([]Subject, error)
	GetByID(id int64) (*Subject, error)
	DeleteByID(id int64) error
}
