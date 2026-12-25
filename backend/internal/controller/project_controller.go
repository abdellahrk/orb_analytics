package controller

import (
	"analytics/internal/dto"
	"analytics/internal/model"
	"analytics/internal/utils"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ProjectController struct {
	db *sql.DB
}

func NewProjectController(db *sql.DB) *ProjectController {
	return &ProjectController{db:db}
}

func (c *ProjectController) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", c.List)
	r.Post("/new", c.Create)
	return r
}

func (c *ProjectController) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	rows, err := c.db.Query("SELECT * FROM projects")

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	defer rows.Close()

	var projects []model.Project

	for rows.Next() {
		var project model.Project
		if err := rows.Scan(&project.ID, &project.Name, &project.PublicKey, &project.CreatedAt); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		projects = append(projects, project)
	}

	json.NewEncoder(w).Encode(projects)

	w.WriteHeader(http.StatusOK)
}

func (c *ProjectController) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req dto.NewProject
	projectKey, err := utils.GenerateProjectKey()

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
	}

	var project model.Project

	err = c.db.QueryRow(`
	    INSERT INTO projects (name, public_key)
	    VALUES ($1, $2)
	    RETURNING id, created_at, name, public_key
	`, req.Name, projectKey).Scan(
		&project.ID,
		&project.CreatedAt,
		&project.Name,
		&project.PublicKey,
	)

	if err != nil {
		log.Printf("create project: %v", err)
		http.Error(w, "could not create project", http.StatusInternalServerError)
		return
	}

	var projectId string
	err = c.db.QueryRow(`
		INSERT INTO project_keys (project_id, public_key)
		VALUES ($1, $2)
		RETURNING id
	`, project.ID, projectKey).Scan(&projectId)


	if err != nil {
		log.Printf("create project: %v", err)
		http.Error(w, "could not create project key", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(project); err != nil {
		log.Printf("encode response: %v", err)
	}
}
