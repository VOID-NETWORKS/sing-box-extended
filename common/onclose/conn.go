package onclose

import (
	"net"
	"sync"
)

type CloseHandlerFunc = func()

type Conn struct {
	net.Conn
	onClose func()
	once    sync.Once
}

func NewConn(conn net.Conn, onClose func()) *Conn {
	return &Conn{Conn: conn, onClose: onClose}
}

func (c *Conn) Close() error {
	c.once.Do(c.onClose)
	return c.Conn.Close()
}

type PacketConn struct {
	net.PacketConn
	onClose func()
	once    sync.Once
}

func NewPacketConn(conn net.PacketConn, onClose func()) *PacketConn {
	return &PacketConn{PacketConn: conn, onClose: onClose}
}

func (c *PacketConn) Close() error {
	c.once.Do(c.onClose)
	return c.PacketConn.Close()
}

// Upstream lets callers reach the conn inside, as the limiters' wrappers do:
// an inbound such as anytls answers its client only when the router's report
// of a successful outbound gets through to it.
func (c *Conn) Upstream() any { return c.Conn }

func (c *PacketConn) Upstream() any { return c.PacketConn }
