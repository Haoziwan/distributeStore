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
type TCPTransportOps struct {
	ListenAddr string
	HandshakeFunc HandshakeFunc
	Decoder       Decoder
}


type TCPTransport struct {
	TCPTransportOps
	listener      net.Listener

	mu            sync.RWMutex
	peers         map[net.Addr]Peer
}

func NewTCPTransport(opts TCPTransportOps) *TCPTransport {
	return &TCPTransport{
		TCPTransportOps: opts,
	}
}

func (t *TCPTransport) ListenAndAccept() error {
	ln, err := net.Listen("tcp", t.ListenAddr)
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
	if err := t.HandshakeFunc(peer); err != nil {
		fmt.Printf("TCPhandshake failed: %v", err)
		return
	}
	//read loop
	// buf := make([]byte, 1024)
	msg := &Message{}
	for {
		// n, err := conn.Read(buf)
		// if err != nil {
		// 	fmt.Printf("read message failed: %v", err)
		// 	continue
		// }
		// fmt.Printf("receive message: %s\n", buf[:n])

		if err := t.Decoder.Decode(conn, msg); err != nil {
			fmt.Printf("decode message failed: %v", err)
			continue
		}
		fmt.Printf("receive message: %v\n", msg)
	}
	
}
