package chat


type Message struct {
	sender *Client
	content []byte
}