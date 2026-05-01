package main

import (
	"encoding/json"
	"log"
	"net/http"

	"snake-server/internal/config"
	"snake-server/internal/game"
	"snake-server/internal/room"
	"snake-server/internal/user"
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
	
	// 初始化房间数据库
	manager, err := room.NewManager(hub, "./rooms.db")
	if err != nil {
		log.Fatal("Failed to initialize room database:", err)
	}
	defer manager.Close()
	
	// 初始化用户数据库
	userManager, err := user.NewManager("./users.db")
	if err != nil {
		log.Fatal("Failed to initialize user database:", err)
	}
	defer userManager.Close()

	go hub.Run()

	// CORS 中间件
	corsMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next(w, r)
		}
	}

	http.HandleFunc("/health", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	http.HandleFunc("/api/rooms", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(manager.GetRoomList())
	}))

	// 用户 API
	http.HandleFunc("/api/user", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodOptions:
			userManager.HandleGetUser(w, r)
		case http.MethodPost:
			userManager.HandleRegisterUser(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))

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
	log.Printf("Received message: type=%s, data=%s", msg.Type, string(msg.Data))

	switch msg.Type {
	case "device_id":
		var data struct {
			DeviceID string `json:"deviceId"`
		}
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			client.DeviceID = data.DeviceID
			log.Printf("Client device ID set: %s", data.DeviceID)
		}

	case ws.MsgJoinRoom:
		var data struct {
			RoomID string `json:"roomId"`
			Name   string `json:"name"`
		}
		if err := json.Unmarshal(msg.Data, &data); err != nil {
			log.Printf("Error unmarshaling join_room: %v", err)
			sendError(client, 400, "invalid message format")
			return
		}

		log.Printf("Player %s joining room %s", data.Name, data.RoomID)

		// 检查是否已经在房间中
		if client.GetRoomID() != "" {
			log.Printf("Client already in room %s", client.GetRoomID())
			sendError(client, 400, "你已经在房间中，请先离开当前房间")
			return
		}

		r := manager.GetOrCreateRoom(data.RoomID)
		
		// 先设置 roomID，这样 AddPlayer 时的广播才能发送到这个客户端
		client.SetRoomID(data.RoomID)
		
		// 创建玩家并添加到房间，使用 DeviceID 作为玩家 ID
		isHost := r.GetPlayerCount() == 0
		playerID := client.DeviceID
		if playerID == "" {
			playerID = client.ID
		}
		player := room.NewPlayer(playerID, client.DeviceID, data.Name, isHost, r.GetPlayerCount())
		client.SetPlayerID(playerID)

		if err := r.AddPlayer(player); err != nil {
			log.Printf("Error adding player: %v", err)
			client.SetRoomID("")
			client.SetPlayerID("")
			sendError(client, 400, err.Error())
			return
		}

		// 广播房间列表更新
		manager.OnRoomChanged()
		
		log.Printf("Player %s joined room %s successfully (isHost: %v)", data.Name, data.RoomID, isHost)

	case ws.MsgLeaveRoom:
		// 支持前端发送 roomId 参数
		var data struct {
			RoomID string `json:"roomId,omitempty"`
		}
		json.Unmarshal(msg.Data, &data)
		
		roomID := client.GetRoomID()
		if roomID == "" && data.RoomID != "" {
			roomID = data.RoomID
		}
		
		// 优先使用 DeviceID，然后是 client.ID
		playerID := client.DeviceID
		if playerID == "" {
			playerID = client.GetPlayerID()
		}
		if playerID == "" {
			playerID = client.ID
		}
		
		log.Printf("Player leaving room %s (clientID: %s, deviceID: %s, playerID: %s)", roomID, client.ID, client.DeviceID, playerID)
		
		// 先清除客户端的房间ID，这样后续的广播不会发送到这个客户端
		client.SetRoomID("")
		client.SetPlayerID("")
		
		if roomID != "" {
			if r, err := manager.GetRoom(roomID); err == nil {
				r.RemovePlayer(playerID)
				// 广播房间列表更新
				manager.OnRoomChanged()
			}
		}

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
