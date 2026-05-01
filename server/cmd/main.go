package main

import (
	"encoding/json"
	"log"
	"net/http"

	"snake-server/internal/config"
	"snake-server/internal/game"
	"snake-server/internal/room"
	"snake-server/internal/ws"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	cfg := config.Default()
	hub := ws.NewHub()
	manager := room.NewManager(hub)

	go hub.Run()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/api/rooms", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(manager.GetRoomList())
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println(err)
			return
		}

		client := ws.NewClient(conn, hub)
		hub.Register <- client

		go client.WritePump()

		go func() {
			defer func() {
				hub.Unregister <- client
				conn.Close()
			}()

			for {
				_, message, err := conn.ReadMessage()
				if err != nil {
					return
				}

				var msg ws.Message
				if err := json.Unmarshal(message, &msg); err != nil {
					continue
				}

				handleMessage(client, msg, manager)
			}
		}()
	})

	log.Printf("Server starting on %s", cfg.Port)
	if err := http.ListenAndServe(cfg.Port, nil); err != nil {
		log.Fatal(err)
	}
}

func handleMessage(client *ws.Client, msg ws.Message, manager *room.Manager) {
	switch msg.Type {
	case ws.MsgJoinRoom:
		var data struct {
			RoomID string `json:"roomId"`
			Name   string `json:"name"`
		}
		json.Unmarshal(msg.Data, &data)

		r := manager.GetOrCreateRoom(data.RoomID)
		player := room.NewPlayer(client.ID, data.Name, len(r.Players) == 0, len(r.Players))

		if err := r.AddPlayer(player); err != nil {
			sendError(client, 400, err.Error())
			return
		}

		client.SetRoomID(data.RoomID)
		client.SetPlayerID(player.ID)

	case ws.MsgLeaveRoom:
		if r, err := manager.GetRoom(client.GetRoomID()); err == nil {
			r.RemovePlayer(client.GetPlayerID())
		}
		client.SetRoomID("")
		client.SetPlayerID("")

	case ws.MsgUpdateSettings:
		var settings game.GameSettings
		json.Unmarshal(msg.Data, &settings)

		if r, err := manager.GetRoom(client.GetRoomID()); err == nil {
			r.UpdateSettings(settings, client.GetPlayerID())
		}

	case ws.MsgStartGame:
		if r, err := manager.GetRoom(client.GetRoomID()); err == nil {
			r.StartGame(client.GetPlayerID())
		}

	case ws.MsgPlayerInput:
		var dir game.Direction
		json.Unmarshal(msg.Data, &dir)

		if r, err := manager.GetRoom(client.GetRoomID()); err == nil {
			r.HandleInput(client.GetPlayerID(), dir)
		}
	}
}

func sendError(client *ws.Client, code int, message string) {
	errMsg := ws.ErrorData{Code: code, Message: message}
	msg := ws.Message{
		Type: ws.MsgError,
		Data: json.RawMessage(mustMarshal(errMsg)),
	}
	client.Send(msg)
}

func mustMarshal(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
