package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"net/http"
	"time"
)

/*
Duration: 25–30 minutes Objective: Build a RESTful API in Go with PostgreSQL to manage Events.
Event Model
Include:
* id (UUID, auto-generated)
* title (string, required, max 100 characters)
* description (string, optional)
* start_time, end_time (timestamps; start_time < end_time)
* created_at (timestamp, auto-set on creation)
API Endpoints
POST /events
* Accept JSON input
* Validate fields and time constraints
* Persist to DB and return created record with HTTP 201
GET /events
* Return all events ordered by start_time ascending
GET /events/{id}`
* Return event by UUID or HTTP 404 if not found
*/

func main() {
	db, err := newDB()
	if err != nil {
		panic(err)
	}

	//sqlStmt := `
	//create table events (id text not null primary key, title text, description text, start_time NUMERIC, end_time NUMERIC, created_at NUMERIC);
	//`
	//_, err = db.Exec(sqlStmt)
	//if err != nil {
	//	log.Printf("%q: %s\n", err, sqlStmt)
	//	return
	//}

	service := Service{db: &DB{db}}

	handler := Handler{
		service,
	}

	r := chi.NewRouter()
	Routes(handler, r)

	log.Fatal(http.ListenAndServe(":9000", r))
}

type Service struct {
	db pgDB
}

func (s Service) NewEvent(ctx context.Context, event Event) error {
	event.ID = uuid.NewString()
	event.CreatedAt = time.Now().Unix()
	return s.db.Save(ctx, event)
}

func (s Service) GetAllEvents(ctx context.Context) ([]Event, error) {
	return s.db.GetAll(ctx)
}

func (s Service) GetEvent(ctx context.Context, id string) (Event, error) {
	return s.db.GetByID(ctx, id)
}

type Handler struct {
	service Service
}

func (h Handler) NewEventHandler(w http.ResponseWriter, r *http.Request) {
	var evt Event
	body := r.Body
	defer func() {
		_ = body.Close()
	}()

	if err := json.NewDecoder(body).Decode(&evt); err != nil {
		log.Printf("%v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if evt.StartTime > evt.EndTime {
		log.Printf("start time is bigger\n")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.service.NewEvent(r.Context(), evt); err != nil {
		log.Printf("%v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func Routes(handler Handler, r chi.Router) {
	r.Post("/events", handler.NewEventHandler)
}

// DB
//

func newDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./events.db")
	if err != nil {
		return nil, err
	}

	return db, nil
}

type DB struct {
	*sql.DB
}

func (D *DB) Save(ctx context.Context, evt Event) error {
	_, err := D.ExecContext(ctx, "insert into events values ($1, $2, $3, $4, $5, $6)",
		evt.ID,
		evt.Title,
		evt.Description,
		evt.StartTime,
		evt.EndTime,
		evt.CreatedAt,
	)

	return err
}

func (D *DB) GetAll(ctx context.Context) ([]Event, error) {
	//TODO implement me
	panic("implement me")
}

func (D *DB) GetByID(ctx context.Context, id string) (Event, error) {
	//TODO implement me
	panic("implement me")
}

type pgDB interface {
	Save(ctx context.Context, evt Event) error
	GetAll(ctx context.Context) ([]Event, error)
	GetByID(ctx context.Context, id string) (Event, error)
}

type Event struct {
	ID          string `json:"id"`
	Title       string `json:"title" validate:"required,lte=100"`
	Description string `json:"description"`
	StartTime   int64  `json:"start_time"`
	EndTime     int64  `json:"end_time"`
	CreatedAt   int64  `json:"created_at"`
}
