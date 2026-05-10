package database

import (
	"database/sql"
	"fmt"
)

var DB *sql.DB

// Opens database and create database tables
func InitDB() error {
	var err error
	// Set up database connection
	DB, err = sql.Open("sqlite3", "./data/database.db")
	if err != nil {
		return fmt.Errorf("failed to open database: %w\n", err)
	}
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w\n", err)
	}
	// Creates tables
	if _, err = DB.Exec(`CREATE TABLE IF NOT EXIST drivers
	(name TEXT, rating INTEGER, numberOfRides INTEGER,
	driving TEXT)`); err != nil {
		return fmt.Errorf("failed to create driver table: %w\n", err)
	}
	if _, err = DB.Exec(`CREATE TABLE IF NOT EXIST users(name TEXT)`); err != nil {
		return fmt.Errorf("failed to create users table: %w\n", err)
	}
	if _, err = DB.Exec(`CREATE TABLE IF NOT EXIST
	 session (session TEXT, expiryTime INTEGER)`); err != nil {
		return fmt.Errorf("failed to create session table: %w\n", err)
	}
	return nil
}
