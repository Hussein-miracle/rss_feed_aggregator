package main

import (
	"database/sql"
	_ "fmt"
	"log"
	"net/http"
	"os"
	"rss_feed_aggregator/internal/database"
	"time"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type ApiConfig struct {
	DB *database.Queries
}

func main() {

	// feed,err := URLToRSSFeed("https://wagslane.dev/index.xml")

	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println(feed)

	godotenv.Load()


	port := os.Getenv("PORT")

	if port == "" {
		log.Fatal("Port is not found in the environment")
	}

	dbUrl := os.Getenv("DB_URL")

	if dbUrl == "" {
		log.Fatal("DB_URL not found in the environment variables")
	}


	// sql

	conn,err := sql.Open("postgres",dbUrl)

	if err != nil {
		log.Fatal("Error connecting to db..",err)
	}

	db := database.New(conn)

	apiConfig := ApiConfig {
		DB: db,
	}

	go startScrapping(db,10,time.Minute)

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))



	v1router := chi.NewRouter()
	v1router.Get("/healthz",handlerReadiness)
	v1router.Get("/err",handleError)
	v1router.Post("/users",apiConfig.handlerCreateUser)
	v1router.Get("/users",apiConfig.middlewareAuth(apiConfig.handlerGetUser))
	v1router.Post("/feeds",apiConfig.middlewareAuth(apiConfig.handlerCreateFeed))
	v1router.Get("/feeds",apiConfig.handlerGetFeeds)
	v1router.Post("/feed_follows",apiConfig.middlewareAuth(apiConfig.handlerCreateFeedFollow))
	v1router.Get("/feed_follows",apiConfig.middlewareAuth(apiConfig.handlerGetFeedFollows))
	v1router.Delete("/feed_follows/{feedFollowId}",apiConfig.middlewareAuth(apiConfig.handlerDeleteFeedFollow))
	v1router.Get("/posts",apiConfig.middlewareAuth(apiConfig.handlerGetPostsForUser))
	router.Mount("/v1",v1router)
	server := &http.Server{
		Handler: router,
		Addr: ":" + port,
	}

	log.Printf("Server starting on port %v",port)
	err = server.ListenAndServe()

	if err != nil {
		log.Fatal(err)
	}



}
