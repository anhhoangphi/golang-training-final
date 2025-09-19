package main

import (
	"blogapi/internal/cache"
	"blogapi/internal/search"
	"log"
	"net/http"
	"os"

	"blogapi/internal/handlers"
	"github.com/gorilla/mux"
)

func main() {
	cache.InitializeRedis()
	search.InitializeElasticsearchClient()

	r := mux.NewRouter()
	importHandlers(r)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))

}

func importHandlers(r *mux.Router) {
	r.HandleFunc("/posts/search", search.SearchPosts).Methods("GET")
	r.HandleFunc("/posts/tag/{tag}", search.SearchByTag).Methods("GET")
	r.HandleFunc("/posts", handlers.CreatePost).Methods("POST")
	r.HandleFunc("/posts/{id}", handlers.GetPost).Methods("GET")
	r.HandleFunc("/posts/{id}", handlers.UpdatePost).Methods("PUT")
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Ok!"))
	})
}
