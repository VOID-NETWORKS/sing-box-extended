package onclose

import (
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

func TestHandshakeSuccessReachesTheInnerConn(t *testing.T) {
	inner := &handshakeConn{}
	if err := N.ReportConnHandshakeSuccess(NewConn(inner, func() {}), nil); err != nil {
		t.Fatal(err)
	}
	if !inner.succeeded {
		t.Error("handshake success did not reach the conn inside")
	}
	innerPacket := &handshakePacketConn{}
	if err := N.ReportPacketConnHandshakeSuccess(NewPacketConn(innerPacket, func() {}), nil); err != nil {
		t.Fatal(err)
	}
	if !innerPacket.succeeded {
		t.Error("handshake success did not reach the packet conn inside")
	}
}
