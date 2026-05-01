package user

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	DeviceID string `json:"deviceId"`
	Username string `json:"username"`
	RoomID   string `json:"roomId,omitempty"`
}

type Manager struct {
	db *sql.DB
	mu sync.RWMutex
}

func NewManager(dbPath string) (*Manager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// 创建用户表
	createTable := `
	CREATE TABLE IF NOT EXISTS users (
		device_id TEXT PRIMARY KEY,
		username TEXT NOT NULL UNIQUE,
		room_id TEXT
	);
	`
	if _, err := db.Exec(createTable); err != nil {
		return nil, err
	}

	// Migration: add room_id if not exists
	_, err = db.Exec("ALTER TABLE users ADD COLUMN room_id TEXT")
	if err != nil && !strings.Contains(err.Error(), "duplicate column") {
		log.Printf("Migration note: %v", err)
	}

	log.Printf("User database initialized at %s", dbPath)
	return &Manager{db: db}, nil
}

func (m *Manager) GetUser(deviceID string) *User {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var user User
	var roomID sql.NullString
	err := m.db.QueryRow("SELECT device_id, username, room_id FROM users WHERE device_id = ?", deviceID).Scan(&user.DeviceID, &user.Username, &roomID)
	if err != nil {
		return nil
	}
	if roomID.Valid {
		user.RoomID = roomID.String
	}
	return &user
}

func (m *Manager) RegisterUser(deviceID, username string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查用户名是否已存在
	var count int
	err := m.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("用户名已被占用")
	}

	// 检查设备是否已注册
	var existingUsername string
	err = m.db.QueryRow("SELECT username FROM users WHERE device_id = ?", deviceID).Scan(&existingUsername)
	if err == nil {
		// 设备已注册，更新用户名
		_, err = m.db.Exec("UPDATE users SET username = ? WHERE device_id = ?", username, deviceID)
		return err
	}

	// 插入新用户
	_, err = m.db.Exec("INSERT INTO users (device_id, username) VALUES (?, ?)", deviceID, username)
	return err
}

func (m *Manager) Close() error {
	return m.db.Close()
}

func (m *Manager) HandleGetUser(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("deviceId")
	if deviceID == "" {
		http.Error(w, "deviceId is required", http.StatusBadRequest)
		return
	}

	user := m.GetUser(deviceID)
	if user == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "user not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (m *Manager) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceID string `json:"deviceId"`
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.DeviceID == "" || req.Username == "" {
		http.Error(w, "deviceId and username are required", http.StatusBadRequest)
		return
	}

	if err := m.RegisterUser(req.DeviceID, req.Username); err != nil {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m.GetUser(req.DeviceID))
}
