package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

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
	conn.SetReadLimit(2000) // bytes

	// Must exceed historyLimit: loadHistory fills it before writeMessages starts.
	c := &Client{send: make(chan []byte, 2*historyLimit)}
	room.loadHistory(c)
	room.join <- c
	defer func() { room.leave <- c }()

	go writeMessages(conn, c)
	room.readMessages(conn)
}

// loadHistory queues old messages from Neon for a new client.
func (room *Room) loadHistory(c *Client) {
	history, err := room.store.recent(context.Background())
	if err != nil {
		log.Println("history:", err)
		return
	}
	for _, body := range history {
		c.send <- []byte(body)
	}
}

// writeMessages sends messages from the room to one browser.
func writeMessages(conn *websocket.Conn, c *Client) {
	defer conn.CloseNow()
	for msg := range c.send {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := conn.Write(ctx, websocket.MessageText, msg)
		cancel()
		if err != nil {
			return
		}
	}
}

// readMessages saves and broadcasts whatever one browser sends.
func (room *Room) readMessages(conn *websocket.Conn) {
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		_, data, err := conn.Read(ctx)
		cancel()
		if err != nil {
			log.Println("client left:", err)
			return
		}
		room.saveMessage(string(data))
		room.broadcast <- data
	}
}

func (room *Room) saveMessage(body string) {
	if err := room.store.save(context.Background(), body); err != nil {
		log.Println("save:", err)
	}
}
