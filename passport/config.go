package passport

import "time"

type Config struct {
	// Store: OBRIGATÓRIO. O consumidor traz o dele.
	Store UserStore

	// SessionTTL: opcional. Default 10min.
	SessionTTL time.Duration
}

func (c *Config) applyDefaults() {
	if c.SessionTTL == 0 {
		c.SessionTTL = 10 * time.Minute
	}
}
