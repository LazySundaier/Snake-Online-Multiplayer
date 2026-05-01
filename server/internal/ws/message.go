package ws

import "encoding/json"

type MessageType string

const (
	// Client -> Server
	MsgJoinRoom       MessageType = "join_room"
	MsgLeaveRoom      MessageType = "leave_room"
	MsgUpdateSettings MessageType = "update_settings"
	MsgStartGame      MessageType = "start_game"
	MsgPlayerInput    MessageType = "player_input"
	MsgChatMessage    MessageType = "chat_message"
	MsgPlayerConfirm  MessageType = "player_confirm"

	// Server -> Client
	MsgRoomState  MessageType = "room_state"
	MsgGameState  MessageType = "game_state"
	MsgPlayerDied MessageType = "player_died"
	MsgGameOver   MessageType = "game_over"
	MsgError      MessageType = "error"
)

type Message struct {
	Type      MessageType     `json:"type"`
	Data      json.RawMessage `json:"data"`
	Timestamp int64           `json:"timestamp"`
}

type ErrorData struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
