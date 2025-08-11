package models
// This is where everything pretaining the creating of the events for the app is created
import (
	"Events_api/db"
	"time"
)

type Event struct {
	ID          int64
	Title       string    `binding:"required"`
	Description string    `binding:"required"`
	Location    string    `binding:"required"`
	DateTime    time.Time `binding:"required"`
	UserID      int64
}

//var events = []Event{}

func (e *Event) Save() error {
	// later: add to the database
	// the query variable creates an sql command for the required query to be executed
	query := ` 
	
	INSERT INTO  events(title, description, location, dateTime, user_id)
	
	VALUES(?, ?, ?, ?, ?)
	`
	stmt, err := db.DB.Prepare(query) // this is a function that executes the query
	if err != nil {
		return err
	}
	defer stmt.Close() //defer ensures that the statement is closed after execution and error handling if error is nil
	result, err := stmt.Exec(e.Title, e.Description, e.Location, e.DateTime, e.UserID) // the Insert into query is executed with the actual values in the struct

	if err != nil {
		return err
	}
	id, err := result.LastInsertId() //The id of the newly inserted record is retrieved and storwed back in the struct
	e.ID = id

	return err
}

func GetAllEvents() ([]Event, error) {

	query := "SELECT * FROM events" // A query that oerforms the get all events function is created and stored in the query variiable
	rows, err := db.DB.Query(query) // This results in returning rows of the data in the events database

	if err != nil {
		return nil, err
	}

	defer rows.Close() // defer ensures that the rows query is closed after execution and error handling. This prevents memory leaks
	
	// I want to understand the block of code from here. Use another chatgpt for this
	var events []Event // this holds all the events extracted from the database

	for rows.Next() {

		var event Event // This is where each identical row from tthe event database is stored in before it is stored in the events variable i think

		err := rows.Scan(&event.ID, &event.Title, &event.Description, &event.Location, &event.DateTime, &event.UserID)

		if err != nil {
			return nil, err
		}

		events = append(events, event)

	}
	// to here
	return events, nil
}

func GetEventByID(id int64) (*Event, error) { // a single event is retrieved by its id
	query := "SELECT * FROM events WHERE id = ?"

	row := db.DB.QueryRow(query, id) // executes te query to return the row with the required id

	var event Event

	err := row.Scan(&event.ID,  &event.Title, &event.Description, &event.Location, &event.DateTime, &event.UserID)// this maps the row into the event struct

	if err != nil {
		return nil, err
	}

	return &event, nil // returns the event with the identified id
}

func (event Event) Update() error { // Why use a method in this scenario?? use another chatgpt for this
	// A query that updates an event in a database
	query := `
	
	UPDATE events
	SET title = ?, description = ?, location = ?, dateTime = ?
	WHERE id = ?
	
	`

	stmt, err := db.DB.Prepare(query)// Preparing the query in  the database for execution
	if err != nil {
		return err
	}

	defer stmt.Close() // defers ensurs the query is closed after performing its task to prevent memory leakage

	_, err = stmt.Exec(event.Title, event.Description, event.Location, event.DateTime, event.ID) // this is where the query gets executed
	return err

}

func (event Event) Delete() error { // Check if this code is correct in the new chatgpt
	// So i think there are 3 stages to this thing:
	//1. Create the query and assign to a variable
	//2. Prepare the Query to be executed
	// 3. Execute the query as intended
	query := " DELETE FROM events WHERE id = ?"

	stmt, err := db.DB.Prepare(query)// The query is prepared and stored in the stmt variable
	if err != nil {
		return err
	}

	defer stmt.Close() // defer theclose till the stmt is executed and closes to prevent memory leakage

	_, err = stmt.Exec(event.ID) // Execution of the query
	return err

}

func (e Event) Register(userId int64) error { // Why is this code in the event model instead of the users model

	query := "INSERT INTO registrations(event_id, user_id) VALUES(?,?)"

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userId)

	return err
}

func (e Event) CancelRegistration(userId int64) error { // What should be my thought process when creating codes like this

	query := "DELETE FROM registrations WHERE event_id = ? AND user_id = ?"

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userId)

	return err

}
