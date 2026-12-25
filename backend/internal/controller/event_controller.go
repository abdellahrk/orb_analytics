package controller

import (
	"analytics/internal/dto"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type EventController struct {
	db *sql.DB
}

func NewEventController(db *sql.DB) *EventController {
	return &EventController{db:db}
}

func (c *EventController) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/new", c.Create)
	return r
}

func (c *EventController) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req dto.NewEvent

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.PublicKey = strings.TrimSpace(req.PublicKey)

	if req.PublicKey == "" {
	    http.Error(w, "invalid project key", http.StatusUnauthorized)
	    return
	}

	var projectID string
	err := c.db.QueryRow(
    	"SELECT id::text FROM projects WHERE public_key = $1",
     	req.PublicKey,
	).Scan(&projectID)


	if err == sql.ErrNoRows {
    	http.Error(w, "invalid project key", http.StatusUnauthorized)
     	return
	}

	if err != nil {
	    http.Error(w, "failed to validate project", http.StatusInternalServerError)
	    return
	}

	statusCode := http.StatusOK
	var eventID string

	err = c.db.QueryRow(`
    INSERT INTO events (
        event_type,
        url,
        referrer,
        session_id,
        project_id,
        user_agent,
        status_code,
        time
    )
    VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
    RETURNING id
	`,
    req.EventType,
    req.URL,
    req.Referrer,
    req.SessionID,
    projectID,
    r.UserAgent(),
    statusCode,
	).Scan(&eventID)

	if err != nil {
		http.Error(w, "Cannot add event", http.StatusUnprocessableEntity)
    	return
	}

	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(map[string]string {
		"id": eventID,
	}); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}
