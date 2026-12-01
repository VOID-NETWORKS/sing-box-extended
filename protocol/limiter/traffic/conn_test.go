package traffic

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

func (noLimit) Can(uint64) error { return nil }
func (noLimit) Add(uint64) error { return nil }

// Inbounds such as anytls answer the client only when the outbound side
// reports success through the conn; the limiters' wrappers must let that
// report through.
func TestWrappersPassHandshakeSuccess(t *testing.T) {
	ctx := context.Background()
	for name, wrap := range map[string]func(net.Conn) net.Conn{
		"download":      func(c net.Conn) net.Conn { return connWithDownloadTrafficWrapper(ctx, c, noLimit{}, false) },
		"upload":        func(c net.Conn) net.Conn { return connWithUploadTrafficWrapper(ctx, c, noLimit{}, false) },
		"bidirectional": func(c net.Conn) net.Conn { return connWithBidirectionalTrafficWrapper(ctx, c, noLimit{}, false) },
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
			return packetConnWithDownloadTrafficWrapper(ctx, c, noLimit{}, false)
		},
		"upload": func(c net.PacketConn) net.PacketConn {
			return packetConnWithUploadTrafficWrapper(ctx, c, noLimit{}, false)
		},
		"bidirectional": func(c net.PacketConn) net.PacketConn {
			return packetConnWithBidirectionalTrafficWrapper(ctx, c, noLimit{}, false)
		},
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
