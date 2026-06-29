package config

type Config struct {
	HTTPAddr string
	DBPath   string
}

func Load() Config {
	return Config{
		HTTPAddr: "127.0.0.1:3200",
		DBPath:   "data/tinyweb.db",
	}
}
