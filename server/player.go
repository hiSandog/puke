package main

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Player struct {
	ID      string
	Conn    *websocket.Conn
	Hand    []Card
	JoinSeq int
	writeMu sync.Mutex
}

// SendMessage safely writes a message to this player's WebSocket connection.
func (p *Player) SendMessage(msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	p.Conn.SetWriteDeadline(time.Time{})
	return p.Conn.WriteMessage(websocket.TextMessage, data)
}

func (p *Player) SerializeCards() []string {
	result := make([]string, len(p.Hand))
	for i, c := range p.Hand {
		result[i] = c.String()
	}
	return result
}

func (p *Player) HandCount() int {
	return len(p.Hand)
}

func (p *Player) RemoveCards(toRemove []Card) {
	remain := make([]Card, 0, len(p.Hand)-len(toRemove))
	for _, h := range p.Hand {
		found := false
		for _, r := range toRemove {
			if h == r {
				found = true
				break
			}
		}
		if !found {
			remain = append(remain, h)
		}
	}
	p.Hand = remain
}
