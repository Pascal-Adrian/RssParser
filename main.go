package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Pascal-Adrian/RssParser/internal/database"
	chi "github.com/go-chi/chi"
	cors "github.com/go-chi/cors"
	dotenv "github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	dotenv.Load(".env")

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT environment variable not set")
		return
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL environment variable not set")
		return
	}

	connection, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Error connecting to the database:", err)
		return
	}

	apiCfg := &apiConfig{
		DB: database.New(connection),
	}

	go startScraping(apiCfg.DB, 10, time.Minute)

	fmt.Println("Port:", port)

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
	}))

	v1Router := chi.NewRouter()
	v1Router.Get("/ready", handlerReadiness)
	v1Router.Get("/error", handlerError)
	v1Router.Post("/user", apiCfg.handlerUser)
	v1Router.Get("/user", apiCfg.MiddlewareAuth(apiCfg.handlerGetUserByApiKey))
	v1Router.Get("/user/posts", apiCfg.MiddlewareAuth(apiCfg.handlerGetPostsForUser))

	v1Router.Post("/feeds", apiCfg.MiddlewareAuth(apiCfg.handlerFeed))
	v1Router.Get("/feeds", apiCfg.handlerGetFeedById)

	v1Router.Post("/feed_follows", apiCfg.MiddlewareAuth(apiCfg.handlerFeedFollows))
	v1Router.Get("/feed_follows", apiCfg.MiddlewareAuth(apiCfg.handlerGetFeedFollows))
	v1Router.Delete("/feed_follows/{id}", apiCfg.MiddlewareAuth(apiCfg.handlerDeleteFeedFollow))

	router.Mount("/v1", v1Router)

	server := &http.Server{
		Handler: router,
		Addr:    ":" + port,
	}

	log.Printf("Server starting on port %v", port)
	err = server.ListenAndServe()

	if err != nil {
		log.Fatal(err)
	}
}
