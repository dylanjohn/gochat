package main

import (
	"context"
	"log"
	"net/http"
	"os"
)

func main() {
	auth := newAuth(mustEnv("CHAT_PASSWORD"))

	store, err := newStore(context.Background(), mustEnv("DATABASE_URL"))
	if err != nil {
		log.Fatal("database: ", err)
	}

	room := newRoom()
	room.store = store
	go room.run()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("listening on port", port)
	log.Fatal(http.ListenAndServe(":"+port, newMux(auth, room)))
}

func newMux(auth *Auth, room *Room) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", auth.showLogin)
	mux.HandleFunc("POST /login", auth.login)
	mux.HandleFunc("POST /logout", auth.logout)
	mux.HandleFunc("GET /{$}", auth.require(handleHome))
	mux.HandleFunc("GET /ws", auth.require(room.handleWS))
	return mux
}

func mustEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatal(name + " is not set")
	}
	return value
}
