package main

type Client struct {
	send chan []byte
}

type Room struct {
	store     *Store
	join      chan *Client
	leave     chan *Client
	broadcast chan []byte
}

func newRoom() *Room {
	return &Room{
		join:      make(chan *Client),
		leave:     make(chan *Client),
		broadcast: make(chan []byte),
	}
}

func (r *Room) run() {
	clients := make(map[*Client]bool)
	for {
		select {
		case c := <-r.join:
			clients[c] = true
		case c := <-r.leave:
			if clients[c] {
				delete(clients, c)
				close(c.send)
			}
		case msg := <-r.broadcast:
			for c := range clients {
				select {
				case c.send <- msg:
				default: // too slow, so drop them
					delete(clients, c)
					close(c.send)
				}
			}
		}
	}
}
