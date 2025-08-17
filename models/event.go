package models // all logic here that deals with storing event data in database
import (
	"log"
	"time"

	"github.com/mahipalpanwar-7/RestAPI/db"
)

type Event struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	DateTime    time.Time `json:"dateTime" binding:"required"`
	UserID      int64     `json:"userid"` // Optional: depends on your API
}

// creating a empty slice
//var events = []Event{}

func (e *Event) Save() error {
	//  add it to a database
	query := `
	insert into events (name,description,location,dateTime,user_id)
	values(?,?,?,?,?)`
	stmt, err := db.DB.Prepare(query) //  using prepare stored in memory and after heighly reused
	if err != nil {
		log.Println("DB Insert error:", err)

		return err
	}
	defer stmt.Close()
	result, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID) // exec used when we data changed
	if err != nil {
		log.Println("DB Insert error:", err)

		return err
	}
	id, err := result.LastInsertId()
	e.ID = id
	return err
	// events = append(events, e)
}

func GetAllEvents() ([]Event, error) {
	query := "select * from events"
	rows, err := db.DB.Query(query) // db is package here  , QUERY used when we normally have a query
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event

	for rows.Next() {
		var event Event
		err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID)
		if err != nil {
			return nil, err
		}

		// updating events slice

		events = append(events, event)

	}

	return events, nil
}

func GetEventByID(id int64) (*Event, error) {
	query := "select * from events where id=?"
	row := db.DB.QueryRow(query, id) // Queryrow() for fetching a single row , for rows.Next() = used for multiple row

	var event Event
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (event Event) Update() error {
	query := `
	UPDATE events
	SET name= ?, description= ? ,location= ? ,dateTime= ? 
	WHERE id= ?
	`

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}
	defer stmt.Close() // close if we have a prepare statement

	_, err = stmt.Exec(event.Name, event.Description, event.Location, event.DateTime, event.ID)
	return err
}

func (event Event) DeleteEvent() error {
	query := "DELETE FROM events where id=?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(event.ID)
	return err
}
