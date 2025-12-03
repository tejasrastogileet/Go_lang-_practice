package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	ConnectDB()

	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API Running"))
	})

	r.Get("/users", GetUsers)
	r.Post("/login", LoginUser)

	log.Println("Server running at :8080")
	http.ListenAndServe(":8080", r)
}
