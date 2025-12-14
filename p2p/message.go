package p2p

//message represents any arbitrary data that is being 
// sent over each transprot betwenn two nodes in the network
type Message struct {
	Payload []byte
}