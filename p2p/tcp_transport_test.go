package p2p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTCPTransport(t *testing.T) {
	listenAddr := ":4000"
	tr := NewTCPTransport(TCPTransportOps{
		ListenAddr: listenAddr,
		HandshakeFunc: NOPHandshakeFunc,
		Decoder: GOBDecoder{},
	})

	assert.Equal(t, listenAddr, tr.ListenAddr)

	//Server 
	assert.Nil(t, tr.ListenAndAccept())

	select{}
}