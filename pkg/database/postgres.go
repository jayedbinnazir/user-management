package database

import (
	"database/sql"
	"fmt"
	"log"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	DbSsl    bool
}

func ConnectDb(cfg *DatabaseConfig) (*sql.DB, error) {

	//Load Database
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.Name,
	)

	fmt.Println("dsn--->", dsn)
	db, dbErr := sql.Open("postgres", dsn)

	if dbErr != nil {
		log.Fatal(dbErr)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("✅🗄️ Database connection successful")

	return db, nil
}
