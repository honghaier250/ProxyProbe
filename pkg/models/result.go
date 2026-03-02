package models

import "fmt"

type ProxyResult struct {
	Target   Target `json:"target"`
	Protocol string `json:"protocol"` // "http", "socks5"
}

func (r ProxyResult) String() string {
	return fmt.Sprintf("[%s] %s:%d", r.Protocol, r.Target.IP, r.Target.Port)
}
