package models

import "fmt"

type Target struct {
	IP           string
	Port         int
	ProtocolHint string // Suggests which protocol to try first (e.g. "http", "socks5")
}

func (t Target) String() string {
	return fmt.Sprintf("%s:%d", t.IP, t.Port)
}
