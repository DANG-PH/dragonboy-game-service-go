package transport

type Client interface {
	Send([]byte)
	UserID() int32
	MapID() string
}
