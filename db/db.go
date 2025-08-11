/*package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic("Could not connect to database")
	}
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTables()

}

func createTables() {
	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		user_id INTEGER
	)
	`
	_, err := DB.Exec(createEventsTable)

	if err != nil {
		panic("Could not create events table")

	}

}
*/

package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// DB is a global pointer to the SQL database instance
var DB *sql.DB

// InitDB initializes the database, sets connection pools, and creates tables
func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		panic("Could not connect to database: " + err.Error())
	}

	// Optional: Ensure the DB file is actually reachable
	err = DB.Ping()
	if err != nil {
		panic("Database is unreachable: " + err.Error())
	}

	// Set connection pool limits
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	createTables()
}

func createTables() {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	);`
	_, err := DB.Exec(createUsersTable)
	if err != nil {
		panic("Could not create users table: " + err.Error())
	}

	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		user_id INTEGER,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);`
	_, err = DB.Exec(createEventsTable)
	if err != nil {
		panic("Could not create events table: " + err.Error())
	}
	fmt.Println("✅ Events table created or already exists.")

	createRegistrationsTable := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_id INTEGER,
		user_id INTEGER,
		FOREIGN KEY(event_id) REFERENCES events(id),
		FOREIGN KEY(user_id) REFERENCES users(id)
	);`
	_, err = DB.Exec(createRegistrationsTable)
	if err != nil {
		panic("Could not create registrations table: " + err.Error())
	}
	fmt.Println("✅ Registrations table created or already exists.")
}

/*
Optional: You can uncomment this to test DB insert and query

// TestInsert inserts a sample row to test DB functionality
func TestInsert() {
	_, err := DB.Exec(`INSERT INTO events (title, description, location, dateTime, user_id) VALUES (?, ?, ?, ?, ?)`,
		"Sample Event", "This is a test event", "Test Location", "2025-06-01T15:00:00", 1)

	if err != nil {
		panic("Test insert failed: " + err.Error())
	}
	fmt.Println("✅ Test event inserted.")
}

// TestQuery queries and prints events
func TestQuery() {
	rows, err := DB.Query("SELECT id, title FROM events")
	if err != nil {
		panic("Query failed: " + err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			panic("Row scan failed: " + err.Error())
		}
		fmt.Printf("Event ID: %d, Title: %s\n", id, title)
	}
}
*/
