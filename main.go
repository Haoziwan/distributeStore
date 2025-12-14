package main
import (
	"log"
	"github.com/Haoziwan/distributeStore/p2p"
)

func main() {
	ops := p2p.TCPTransportOps{
		ListenAddr: ":3000",
		HandshakeFunc: p2p.NOPHandshakeFunc,
		Decoder: p2p.DefaultDecoder{},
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