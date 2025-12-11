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

	mu            sync.RWMutex
	peers         map[net.Addr]Peer
}

func NewTCPTransport(listenAddrs string) *TCPTransport {
	return &TCPTransport{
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


func(t *TCPTransport) handleConn(conn net.Conn) {
	fmt.Printf("new connection from %s\n", conn.RemoteAddr())
}
