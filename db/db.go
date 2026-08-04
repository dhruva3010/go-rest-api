package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "events.db")
	if err != nil {
		panic("Failed to open database: " + err.Error())
	}
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTable()
}

func createTable() {
	createUsersTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL);`
	_, err := DB.Exec(createUsersTableSQL)
	if err != nil {
		panic("Failed to create users table: " + err.Error())
	}

	createEventTableSQL := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		location TEXT NOT NULL,
		userId INTEGER,
		FOREIGN KEY (userId) REFERENCES users(id));`

	_, err = DB.Exec(createEventTableSQL)
	if err != nil {
		panic("Failed to create events table: " + err.Error())
	}

	createRegistrationsTableSQL := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		eventId INTEGER,
		userId INTEGER,
		FOREIGN KEY (eventId) REFERENCES events(id),
		FOREIGN KEY (userId) REFERENCES users(id));`
	_, err = DB.Exec(createRegistrationsTableSQL)
	if err != nil {
		panic("Failed to create registrations table: " + err.Error())
	}
}
