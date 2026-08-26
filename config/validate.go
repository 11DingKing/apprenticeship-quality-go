package config

import (
	"fmt"
	"net"
)

func Validate(c Config) error {
	if c.Addr == "" {
		return fmt.Errorf("address required")
	}
	if _, e := net.ResolveTCPAddr("tcp", c.Addr); e != nil {
		return fmt.Errorf("invalid address: %w", e)
	}
	if c.DBPath == "" {
		return fmt.Errorf("database path required")
	}
	if c.SessionTTL == "" {
		return fmt.Errorf("session ttl required")
	}
	return nil
}
