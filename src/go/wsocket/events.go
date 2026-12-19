package wsocket

import (
	"flirc/util"
)

const (
	Open  util.EventType = "wsocket.open"
	Close util.EventType = "wsocket.close"
)

type Type string

const (
	Success Type = "success"
	Error   Type = "error"
	Message Type = "message"
)

type Payload []any

func (e Type) String() string {
	return string(e)
}

func (e Type) Is(v any) bool {
	if val, ok := v.(Type); ok {
		return val == e
	}
	return false
}

type Direction bool

const (
	In  Direction = true
	Out Direction = false
)

func (d Direction) IsIncoming() bool {
	return d == In
}

func (d Direction) String() string {
	if d.IsIncoming() {
		return "in"
	}
	return "out"
}

type MessageEvent struct {
	Client *Client
	Type
	Direction
	Params []any
}

func NewMessage(c *Client, d Direction, t Type, v ...any) MessageEvent {
	return MessageEvent{
		Client:    c,
		Direction: d,
		Type:      t,
		Params:    v,
	}
}
