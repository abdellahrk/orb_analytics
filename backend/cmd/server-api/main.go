package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"

	controller "analytics/internal/controller"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func getDBConnection(connectionString string) (*sql.DB, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	return db, nil
}

// type EventRequest struct {
// 	EventType string `json:"eventType"`
// 	URL       string `json:"url"`
// 	Referrer  string `json:"referrer"`
// 	SessionID string `json:"sessionId"`
// }

//go:embed db/migrations/*.sql
var fs embed.FS

//go:embed tracker/tracker.js
var trackerFS embed.FS
func main() {
	if err := godotenv.Load(".env"); err != nil {
        log.Printf("warning: .env not loaded: %v", err)
    }

	dbString := os.Getenv("DATABASE_DSN")

	if dbString == "" {
		log.Fatal("DATABASE_URI environment variable not set")
	}

	parsedURL, err := url.Parse(dbString)
	if err != nil {
		log.Fatalf("invalid DATABASE_URI: %v", err)
	}

	if parsedURL.Scheme == "" {
		log.Fatalf("DATABASE_URI has no scheme: %q", dbString)
	}
	parsedStr, _ := url.Parse(dbString)
	dbMigration := dbmate.New(parsedStr)

	dbMigration.FS = fs
	migrations, err := dbMigration.FindMigrations()
	if err != nil {
		panic(err)
	}
	for _, m := range migrations {
		fmt.Println(m.Version, m.FilePath)
	}

	fmt.Println("\nApplying...")
	err = dbMigration.CreateAndMigrate()
	if err != nil {
		panic(err)
	}

	connectionString := os.Getenv("DATABASE_DSN")

	if connectionString == "" {
		log.Fatal("TIMESCALE_URI environment variable not set")
	}

	db, err := getDBConnection(connectionString)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
	        "https://sajidin.test",
	    },
   		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
        ExposedHeaders:   []string{"Link"},
        AllowCredentials: false,
        MaxAge:           300,
	}))

	projects := controller.NewProjectController(db)
	events := controller.NewEventController(db)


	router.Route("/api", func(r chi.Router) {
		r.Mount("/projects", projects.Routes())
		r.Mount(("/events"), events.Routes())
	})

 	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
  		w.Header().Set("Content-Type", "application/json")
    	w.WriteHeader(http.StatusOK)

        _ = json.NewEncoder(w).Encode(map[string]string{
            "message": "Hello World :D n !",
        })
    })

  	router.Get("/tracker.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, trackerFS,  "tracker/tracker.js")
	})

   router.Post("/api/register", func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

    _ = json.NewEncoder(w).Encode(map[string]string{
        "message": "Register here!",
    })
   })

//   	router.Post("/api/events", func(w http.ResponseWriter, r *http.Request) {
//  		var event model.EventRequest
//
// 		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
// 			http.Error(w, "invalid JSON", http.StatusBadRequest)
// 			return
// 		}
//
// 		log.Printf(
// 			"event type=%s url=%s referrer=%s session_id=%s user_agent=%s",
// 			event.EventType,
// 			event.URL,
// 			event.Referrer,
// 			event.SessionID,
// 			r.UserAgent(),
// 		)
//
// 		log.Printf("ip: %v", strings.Split(r.RemoteAddr, ":")[0])
// 		log.Printf("userAgent: %v", r.UserAgent())
// 		log.Printf("date: %v", time.Now().Nanosecond())
//
// 		statusCode := http.StatusOK
//
// 		_, err := db.Exec(`
// 			INSERT INTO events (
// 				event_type,
// 				url,
// 				referrer,
// 				user_agent,
// 				session_id,
// 				time,
// 				status_code
// 			)
// 			VALUES ($1, $2, $3, $4, $5, NOW(), $6)
// 		`,
// 			event.EventType,
// 			event.URL,
// 			event.Referrer,
// 			r.UserAgent(),
// 			event.SessionID,
// 			statusCode,
// 		)
//
// 		if err != nil {
// 			log.Printf("failed to insert event: %v", err)
// 			http.Error(w, "failed to store event", http.StatusInternalServerError)
// 			return
// 		}
//
// 		w.WriteHeader(http.StatusNoContent)
//    	})

   log.Println("Starting server on :3000")

   if err := http.ListenAndServe(":3000", router); err != nil {
       log.Fatalf("server failed: %v", err)
   }
}
