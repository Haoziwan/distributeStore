package main

import (
	"fmt"
	"log"

	"github.com/Haoziwan/distributeStore/p2p"
)
func OnPeer(peer p2p.Peer) error {
	fmt.Printf("doing something with peer")
	return nil
}
func main() {
	ops := p2p.TCPTransportOps{
		ListenAddr: ":3000",
		HandshakeFunc: p2p.NOPHandshakeFunc,
		Decoder: p2p.DefaultDecoder{},
		OnPeer: OnPeer,
	}
	tr := p2p.NewTCPTransport(ops)

	go func() {
		for{
			msg := <-tr.Consume()
			log.Printf("From %s receive message: %v\n", msg.From, msg)
		}
	}()
	if err := tr.ListenAndAccept(); err != nil {
		log.Fatal(err)
	}

	select{}
}