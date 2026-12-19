package main

import (
	"flirc/util"
	"flirc/wsocket"
	"strconv"
	"strings"
)

// triggers
const (
	GetInput     wsocket.Type = "getInputEvents"
	GetKeymaps   wsocket.Type = "getKeymaps"
	Input        wsocket.Type = "input"
	Connected    wsocket.Type = "connected"
	Disconnected wsocket.Type = "disconnected"
	Status       wsocket.Type = "status"
)

type KeyPair struct {
	Keycode   `json:"code"`
	Keymap    `json:"key"`
	LongPress bool `json:"longPress"`
}

func (k KeyPair) List() []any {
	return []any{
		k.Keycode, k.Keymap, k.LongPress,
	}
}

type InputEvent struct {
	KeyPair
	Remote string `json:"-"`
}

func NewInputEvent(m string) (InputEvent, bool) {

	if len(m) > 0 {
		parts := strings.Split(m, " ")

		if len(parts) == 4 {
			repeat, _ := strconv.Atoi(parts[1])
			return InputEvent{
				Remote:    parts[3],
				Keycode:   Keycode(util.HexToInt(parts[0])),
				Keymap:    Keymap(parts[2]),
				LongPress: repeat > 0,
			}, true
		}

	}
	return InputEvent{}, false
}
