package config

type Config struct {
	Port         string
	MaxRooms     int
	MaxPlayers   int
	GameTickRate int // Hz
}

func Default() *Config {
	return &Config{
		Port:         ":8080",
		MaxRooms:     100,
		MaxPlayers:   16,
		GameTickRate: 10,
	}
}
