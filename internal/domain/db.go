package domain

import (
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() (*gorm.DB, error) {
	var dialector gorm.Dialector

	dbDriver := os.Getenv("DB_DRIVER")

	switch dbDriver {
	case "mysql":
		dsn := "user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
		dialector = mysql.Open(dsn)
	case "postgres":
		// dsn := "host=localhost user=gorm password=gorm dbname=gorm port=5432 sslmode=disable"
		// dialector = postgres.Open(dsn)
	default:
		dialector = sqlite.Open("data.db")
	}

	db, err := gorm.Open(dialector, &gorm.Config{})

	if err != nil {
		log.Fatalf("Connection to database failed : %v", err)
	}

	err = db.AutoMigrate(&Student{}, &Grade{}, &Subject{})

	if err != nil {
		log.Fatalf("Migration failed : %v", err)
	}

	return db, nil

}
