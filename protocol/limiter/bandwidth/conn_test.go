package bandwidth

import (
	"context"
	"net"
	"testing"

	N "github.com/sagernet/sing/common/network"
)

type handshakeConn struct {
	net.Conn
	succeeded bool
}

func (c *handshakeConn) HandshakeSuccess() error {
	c.succeeded = true
	return nil
}

type handshakePacketConn struct {
	net.PacketConn
	succeeded bool
}

func (c *handshakePacketConn) HandshakeSuccess() error {
	c.succeeded = true
	return nil
}

type noLimit struct{}

func (noLimit) WaitN(context.Context, int) error { return nil }
func (noLimit) SetSpeed(uint64)                  {}

// Inbounds such as anytls answer the client only when the outbound side
// reports success through the conn; the limiters' wrappers must let that
// report through.
func TestWrappersPassHandshakeSuccess(t *testing.T) {
	ctx := context.Background()
	for name, wrap := range map[string]func(net.Conn) net.Conn{
		"download":      func(c net.Conn) net.Conn { return connWithDownloadBandwidthWrapper(ctx, c, noLimit{}, false) },
		"upload":        func(c net.Conn) net.Conn { return connWithUploadBandwidthWrapper(ctx, c, noLimit{}, false) },
		"bidirectional": func(c net.Conn) net.Conn { return connWithBidirectionalBandwidthWrapper(ctx, c, noLimit{}, false) },
		"close handler": func(c net.Conn) net.Conn { return NewConnWithCloseHandler(c, func() {}) },
	} {
		inner := &handshakeConn{}
		if err := N.ReportConnHandshakeSuccess(wrap(inner), nil); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !inner.succeeded {
			t.Errorf("%s: handshake success did not reach the inbound conn", name)
		}
	}
	for name, wrap := range map[string]func(net.PacketConn) net.PacketConn{
		"download": func(c net.PacketConn) net.PacketConn {
			return packetConnWithDownloadBandwidthWrapper(ctx, c, noLimit{}, false)
		},
		"upload": func(c net.PacketConn) net.PacketConn {
			return packetConnWithUploadBandwidthWrapper(ctx, c, noLimit{}, false)
		},
		"bidirectional": func(c net.PacketConn) net.PacketConn {
			return packetConnWithBidirectionalBandwidthWrapper(ctx, c, noLimit{}, false)
		},
		"close handler": func(c net.PacketConn) net.PacketConn { return NewPacketConnWithCloseHandler(c, func() {}) },
	} {
		inner := &handshakePacketConn{}
		if err := N.ReportPacketConnHandshakeSuccess(wrap(inner), nil); err != nil {
			t.Fatalf("packet %s: %v", name, err)
		}
		if !inner.succeeded {
			t.Errorf("packet %s: handshake success did not reach the inbound conn", name)
		}
	}
}
