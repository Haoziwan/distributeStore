package p2p

import (
	"fmt"
	"io"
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
//close for peer interface
func (t *TCPPeer) Close() error {
	return t.conn.Close()
}
type TCPTransportOps struct {
	ListenAddr string
	HandshakeFunc HandshakeFunc
	Decoder       Decoder
	OnPeer  func(Peer) error
}


type TCPTransport struct {
	TCPTransportOps
	listener      net.Listener
	rpcch  chan RPC

	mu            sync.RWMutex
	peers         map[net.Addr]Peer
}

func NewTCPTransport(opts TCPTransportOps) *TCPTransport {
	return &TCPTransport{
		TCPTransportOps: opts,
		rpcch: make(chan RPC),
	}
}

func (t *TCPTransport) Consume() <-chan RPC {
	return t.rpcch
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

	defer func() {
		fmt.Printf("connection from %s closed\n", conn.RemoteAddr())
		conn.Close()
	}()

	peer := NewTCPPeer(conn, true)
	if err := t.HandshakeFunc(peer); err != nil {
		fmt.Printf("TCPhandshake failed: %v", err)
		return
	}

	if t.OnPeer != nil {
		if err := t.OnPeer(peer); err != nil {
			fmt.Printf("Onpeer failed: %v", err)
			return
		}
	}
	//read loop
	// buf := make([]byte, 1024)
	msg := &RPC{}
	for {

		err := t.Decoder.Decode(conn, msg); 
		if err == io.EOF || err == net.ErrClosed {
            // 连接正常关闭，退出循环
            break
        }
        if err == io.ErrUnexpectedEOF {
            // 意外的EOF，也应退出循环
            break
        }
		if err != nil {

			fmt.Printf("decode message failed: %v", err)
			return
		}
		msg.From = conn.RemoteAddr()
		//fmt.Printf("From %s receive message: %v\n", msg.From, msg)
		t.rpcch <- *msg
	}
	
}
