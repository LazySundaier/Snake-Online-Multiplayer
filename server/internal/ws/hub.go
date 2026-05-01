package ws

import (
	"encoding/json"
	"log"
	"sync"
)

type Hub struct {
	clients      map[*Client]bool
	Broadcast    chan []byte
	Register     chan *Client
	Unregister   chan *Client
	OnUnregister func(client *Client)
	mu           sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			if h.OnUnregister != nil {
				h.OnUnregister(client)
			}

		case message := <-h.Broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) BroadcastToRoom(roomID string, msg Message) {
	data, _ := json.Marshal(msg)
	h.mu.RLock()

	var clientsToSend []*Client
	for client := range h.clients {
		if client.GetRoomID() == roomID {
			clientsToSend = append(clientsToSend, client)
		}
	}
	h.mu.RUnlock()

	log.Printf("BroadcastToRoom: room=%s, message type=%s, found %d clients", roomID, msg.Type, len(clientsToSend))
	for _, client := range clientsToSend {
		log.Printf("BroadcastToRoom: sending to client %s (device: %s)", client.ID, client.DeviceID)
		select {
		case client.send <- data:
			log.Printf("BroadcastToRoom: sent to client %s", client.ID)
		default:
			// Client buffer full, skip
			log.Printf("BroadcastToRoom: client %s buffer full, skipping", client.ID)
		}
	}
}

func (h *Hub) BroadcastToAll(msg Message) {
	data, _ := json.Marshal(msg)
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		select {
		case client.send <- data:
		default:
			// Client buffer full, skip
		}
	}
}
