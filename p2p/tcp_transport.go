package p2p

import (
	"fmt"
	"net"
	"sync"
)

//TCPPeer represents a remote node over TCP
type TCPPeer struct {
	conn net.Conn

	//if we dial a connection => outbound
	//if we accept a connection => inbound
	outbound bool
}

func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		conn:     conn,
		outbound: outbound,
	}
}

type TCPTransport struct {
	listenAddress string
	listener      net.Listener
	shakeHands     HandshakeFunc
	decoder Decoder

	mu            sync.RWMutex
	peers         map[net.Addr]Peer
}

func NewTCPTransport(listenAddrs string) *TCPTransport {
	return &TCPTransport{
		shakeHands : NOPHandshakeFunc,
		listenAddress: listenAddrs,
	}
}

func (t *TCPTransport) ListenAndAccept() error {
	ln, err := net.Listen("tcp", t.listenAddress)
	if err != nil {
		return err
	}
	t.listener = ln
	go t.startAcceptLoop()
	return nil
}

func (t *TCPTransport) startAcceptLoop() error {
	for {
		conn, err := t.listener.Accept()
		if err != nil {
			fmt.Printf("accept connection failed: %v", err)
		}

		
		go t.handleConn(conn)
	}
}

type Temp struct {

}
func(t *TCPTransport) handleConn(conn net.Conn) {
	fmt.Printf("new connection from %s\n", conn.RemoteAddr())
	peer := NewTCPPeer(conn, true)
	if err := t.shakeHands(peer); err != nil {
		fmt.Printf("handshake failed: %v", err)
		return
	}
	//read loop
	msg := &Temp{}
	for {
		if err := t.decoder.Decode(conn, msg); err != nil {
			fmt.Printf("decode message failed: %v", err)
			continue
		}
		fmt.Printf("receive message: %v\n", msg)
	}
	
}
