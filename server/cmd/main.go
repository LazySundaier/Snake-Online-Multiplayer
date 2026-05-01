package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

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

	// 设置客户端断开连接时的清理逻辑
	hub.OnUnregister = func(client *ws.Client) {
		roomID := client.GetRoomID()
		log.Printf("OnUnregister called for client %s (device: %s), roomID: %s", client.ID, client.DeviceID, roomID)
		if roomID == "" {
			log.Printf("OnUnregister: client %s not in any room, skipping", client.ID)
			return
		}

		r, err := manager.GetRoom(roomID)
		if err != nil {
			log.Printf("OnUnregister: room %s not found, error: %v", roomID, err)
			return
		}

		playerID := client.GetPlayerID()
		if playerID == "" {
			playerID = client.DeviceID
		}

		log.Printf("Client disconnected, removing player %s from room %s", playerID, roomID)

		// 检查是否是房主
		isHost := false
		for _, p := range r.Players {
			if (p.ID == playerID || p.DeviceID == playerID) && p.IsHost {
				isHost = true
				break
			}
		}

		log.Printf("OnUnregister: player %s isHost=%v, room status=%s", playerID, isHost, r.Status)

		if isHost {
			if r.Status == "waiting" || r.Status == "settlement" {
				log.Printf("OnUnregister: host leaving in %s state, destroying room %s", r.Status, roomID)
				manager.DestroyRoom(roomID)
			} else if r.Status == "playing" {
				log.Printf("OnUnregister: host leaving in playing state, transferring host in room %s", roomID)
				r.RemovePlayer(playerID)
				if !r.TransferHost() {
					log.Printf("OnUnregister: no one to transfer host to, destroying room %s", roomID)
					manager.DestroyRoom(roomID)
				} else {
					r.BroadcastRoomState()
				}
			}
		} else {
			// 非房主离开
			log.Printf("OnUnregister: non-host player %s leaving room %s", playerID, roomID)
			r.RemovePlayer(playerID)

			// 检查房间是否为空
			if r.GetPlayerCount() == 0 {
				log.Printf("OnUnregister: room %s is empty, destroying", roomID)
				manager.DestroyRoom(roomID)
			} else {
				log.Printf("OnUnregister: room %s has %d players remaining, broadcasting state", roomID, r.GetPlayerCount())
				r.BroadcastRoomState()
			}
		}

		manager.OnRoomChanged()
	}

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

	// 静态文件服务（生产环境）
	publicDir := "./public"
	if _, err := os.Stat(publicDir); err == nil {
		log.Printf("Serving static files from %s", publicDir)
		
		// 处理静态文件
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			// 如果是API或WebSocket请求，跳过
			if r.URL.Path == "/ws" || r.URL.Path == "/health" {
				return
			}
			if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
				return
			}
			
			// 尝试提供静态文件
			path := filepath.Join(publicDir, r.URL.Path)
			
			// 检查文件是否存在
			if _, err := os.Stat(path); os.IsNotExist(err) {
				// 对于SPA，返回index.html
				path = filepath.Join(publicDir, "index.html")
			}
			
			http.ServeFile(w, r, path)
		})
	}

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

			room := manager.RestoreRoom(data.DeviceID)
			if room != nil {
				var playerID string
				for _, p := range room.Players {
					if p.DeviceID == data.DeviceID {
						playerID = p.ID
						break
					}
				}

				if playerID != "" {
					client.SetRoomID(room.ID)
					client.SetPlayerID(playerID)

					room.BroadcastRoomState()

					if room.Status == "settlement" && room.Rankings != nil {
						room.BroadcastGameOver(room.Rankings)
					}

					if room.Status == "playing" && room.Game != nil {
						room.BroadcastGameState(room.Game.GetState())
					}
				}
			}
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
		roomID := client.GetRoomID()
		log.Printf("MsgLeaveRoom: client %s (device: %s), roomID: %s", client.ID, client.DeviceID, roomID)
		if roomID == "" {
			log.Printf("MsgLeaveRoom: client %s not in any room, skipping", client.ID)
			return
		}

		r, err := manager.GetRoom(roomID)
		if err != nil {
			log.Printf("MsgLeaveRoom: room %s not found, error: %v", roomID, err)
			return
		}

		playerID := client.GetPlayerID()
		if playerID == "" {
			playerID = client.DeviceID
		}

		// Check if player is host
		isHost := false
		for _, p := range r.Players {
			if (p.ID == playerID || p.DeviceID == playerID) && p.IsHost {
				isHost = true
				break
			}
		}

		log.Printf("MsgLeaveRoom: player %s isHost=%v, room status=%s", playerID, isHost, r.Status)

		if isHost {
			if r.Status == "waiting" || r.Status == "settlement" {
				// Destroy room
				log.Printf("MsgLeaveRoom: host leaving in %s state, destroying room %s", r.Status, roomID)
				manager.DestroyRoom(roomID)
			} else if r.Status == "playing" {
				// Transfer host
				log.Printf("MsgLeaveRoom: host leaving in playing state, transferring host in room %s", roomID)
				r.RemovePlayer(playerID)
				if !r.TransferHost() {
					log.Printf("MsgLeaveRoom: no one to transfer host to, destroying room %s", roomID)
					manager.DestroyRoom(roomID)
				} else {
					r.BroadcastRoomState()
				}
			}
		} else {
			log.Printf("MsgLeaveRoom: non-host player %s leaving room %s", playerID, roomID)
			r.RemovePlayer(playerID)

			// 检查房间是否为空
			if r.GetPlayerCount() == 0 {
				log.Printf("MsgLeaveRoom: room %s is empty, destroying", roomID)
				manager.DestroyRoom(roomID)
			} else {
				log.Printf("MsgLeaveRoom: room %s has %d players remaining, broadcasting state", roomID, r.GetPlayerCount())
				r.BroadcastRoomState()
			}
		}

		client.SetRoomID("")
		client.SetPlayerID("")
		manager.OnRoomChanged()

	case ws.MsgUpdateSettings:
		var data struct {
			game.GameSettings
			RoomID string `json:"roomId"`
		}
		json.Unmarshal(msg.Data, &data)

		roomID := client.GetRoomID()
		if roomID == "" {
			roomID = data.RoomID
		}
		playerID := client.GetPlayerID()
		if playerID == "" {
			playerID = client.DeviceID
		}

		log.Printf("UpdateSettings: roomID=%s, playerID=%s", roomID, playerID)
		if r, err := manager.GetRoom(roomID); err == nil {
			if err := r.UpdateSettings(data.GameSettings, playerID); err != nil {
				log.Printf("UpdateSettings failed: %v", err)
				sendError(client, 400, err.Error())
			}
		} else {
			log.Printf("Room not found: %v", err)
		}

	case ws.MsgStartGame:
		var data struct {
			RoomID string `json:"roomId"`
		}
		json.Unmarshal(msg.Data, &data)

		roomID := client.GetRoomID()
		if roomID == "" {
			roomID = data.RoomID
		}
		playerID := client.GetPlayerID()
		if playerID == "" {
			playerID = client.DeviceID
		}

		log.Printf("StartGame: roomID=%s, playerID=%s", roomID, playerID)
		if r, err := manager.GetRoom(roomID); err == nil {
			if err := r.StartGame(playerID); err != nil {
				log.Printf("StartGame failed: %v", err)
				sendError(client, 400, err.Error())
			}
		} else {
			log.Printf("Room not found: %v", err)
		}

	case ws.MsgPlayerInput:
		var data struct {
			game.Direction
			RoomID string `json:"roomId"`
		}
		json.Unmarshal(msg.Data, &data)

		roomID := client.GetRoomID()
		if roomID == "" {
			roomID = data.RoomID
		}
		playerID := client.GetPlayerID()
		if playerID == "" {
			playerID = client.DeviceID
		}

		if r, err := manager.GetRoom(roomID); err == nil {
			r.HandleInput(playerID, data.Direction)
		}

	case ws.MsgPlayerConfirm:
		var data struct {
			RoomID string `json:"roomId"`
		}
		if err := json.Unmarshal(msg.Data, &data); err != nil {
			sendError(client, 400, "invalid message format")
			return
		}

		roomID := client.GetRoomID()
		if roomID == "" {
			roomID = data.RoomID
		}

		playerID := client.GetPlayerID()
		if playerID == "" {
			playerID = client.DeviceID
		}

		r, err := manager.GetRoom(roomID)
		if err != nil {
			sendError(client, 404, "room not found")
			return
		}

		if err := r.ConfirmReady(playerID); err != nil {
			sendError(client, 400, err.Error())
			return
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
