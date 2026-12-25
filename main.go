package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/coder/websocket"
)

func main() {
	room := newRoom()
	go room.run()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleHome)
	mux.HandleFunc("GET /ws", room.handleWS)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("listening on port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func (room *Room) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("accept:", err)
		return
	}
	defer conn.CloseNow()

	c := &Client{send: make(chan []byte, 16)}
	room.join <- c
	defer func() { room.leave <- c }()

	// Writer: room -> this browser
	go func() {
		defer conn.CloseNow()
		for msg := range c.send {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := conn.Write(ctx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}
		}
	}()

	// Reader: this browser -> room
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		_, data, err := conn.Read(ctx)
		cancel()
		if err != nil {
			log.Println("client left:", err)
			return
		}
		room.broadcast <- data
	}
}
