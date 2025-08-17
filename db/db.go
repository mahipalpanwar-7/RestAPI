package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic("could not connect to database")
	}
	if err = DB.Ping(); err != nil {
		log.Fatalf(" Could not ping database: %v", err)
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTables()
}

func createTables() {

	createUserTable := ` create table if not exists users(
	id INTEGER primary key autoincrement,
	email text not null unique,
	password text not null
	)`

	_, err := DB.Exec(createUserTable)
	if err != nil {
		panic("could not create users table")
	}

	createEventsTable := `create table if not exists events (
	id INTEGER primary key autoincrement,
	name TEXT not null,
	description TEXT not null,
	location TEXT not null,
	dateTime DATETIME not null,
	user_id INTEGER,
	FOREIGN KEY (user_id) REFERENCES USERS(id)
	)`

	_, err = DB.Exec(createEventsTable)
	if err != nil {
		log.Fatal("Not Connected")
		panic("could not create events table")
	}
}
