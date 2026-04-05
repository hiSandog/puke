package main

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type MsgType string

const (
	MsgJoin      MsgType = "join"
	MsgPlay      MsgType = "play"
	MsgPass      MsgType = "pass"
	MsgJoined    MsgType = "joined"
	MsgRejected  MsgType = "rejected"
	MsgWait      MsgType = "wait"
	MsgGameStart MsgType = "game_start"
	MsgUpdate    MsgType = "update"
	MsgTurn      MsgType = "turn"
	MsgPlayed    MsgType = "played"
	MsgPassed    MsgType = "passed"
	MsgGameOver  MsgType = "game_over"
)

type Message struct {
	Type     MsgType  `json:"type"`
	PlayerID string   `json:"playerId,omitempty"`
	Cards    []string `json:"cards,omitempty"`
	Count    int      `json:"count,omitempty"`
	Current  string   `json:"currentPlayer,omitempty"`
	Winner   string   `json:"winner,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	IsDealer bool     `json:"isDealer,omitempty"`
}

type Room struct {
	mu      sync.Mutex
	Players []*Player
	joinSeq int
	Game    *Game
	running bool
}

func NewRoom() *Room {
	return &Room{
		Players: make([]*Player, 0, 3),
	}
}

func (r *Room) AddPlayer(conn *websocket.Conn) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.Players) >= 3 {
		return "", false
	}

	r.joinSeq++
	id := fmt.Sprintf("player_%d", r.joinSeq)
	p := &Player{
		ID:      id,
		Conn:    conn,
		JoinSeq: r.joinSeq,
	}
	r.Players = append(r.Players, p)
	return id, true
}

func (r *Room) RemovePlayer(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, p := range r.Players {
		if p.ID == id {
			if p.Conn != nil {
				p.Conn.Close()
			}
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			break
		}
	}

	if r.Game != nil {
		r.Game.Over = true
		r.Game = nil
	}
	r.running = false
}

func (r *Room) findPlayerIdx(id string) int {
	for i, p := range r.Players {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (r *Room) findPlayer(id string) *Player {
	for _, p := range r.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// broadcastAll: thread-safe via per-player writeMu
func (r *Room) broadcastAll(msg Message) {
	for _, p := range r.Players {
		if p.Conn != nil {
			if err := p.SendMessage(msg); err != nil {
				log.Printf("发送消息给 %s 失败: %v", p.ID, err)
			}
		}
	}
}

func (r *Room) broadcastOthersHandCount() {
	if r.Game == nil {
		return
	}
	for _, p := range r.Players {
		counts := make(map[string]int)
		for _, other := range r.Players {
			if other.ID != p.ID {
				counts[other.ID] = other.HandCount()
			}
		}
		for oid, cnt := range counts {
			p.SendMessage(Message{
				Type:     MsgUpdate,
				PlayerID: oid,
				Count:    cnt,
			})
		}
	}
}

func (r *Room) notifyTurn() {
	if r.Game == nil {
		return
	}
	currentPlayer := r.Game.Players[r.Game.CurrentIdx]
	r.broadcastAll(Message{
		Type:    MsgTurn,
		Current: currentPlayer.ID,
	})
	r.broadcastOthersHandCount()
}

func (r *Room) checkAndStartGame() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.Players) != 3 || r.running {
		return
	}

	count := len(r.Players)

	// 发送 wait 消息（同步调用，利用 Player.SendMessage 的互斥锁）
	for _, p := range r.Players {
		p.SendMessage(Message{Type: MsgWait, Count: count})
	}

	time.Sleep(500 * time.Millisecond)

	r.running = true
	players := [3]*Player{r.Players[0], r.Players[1], r.Players[2]}
	r.Game = NewGame(players)

	// 发送游戏开始消息
	for _, p := range r.Players {
		p.SendMessage(Message{
			Type:     MsgGameStart,
			Cards:    p.SerializeCards(),
			IsDealer: p.JoinSeq == 1,
		})
	}

	// 通知出牌顺序
	firstPlayer := r.Game.Players[0]
	r.broadcastAll(Message{
		Type:    MsgTurn,
		Current: firstPlayer.ID,
	})
	r.broadcastOthersHandCount()
}

func (r *Room) handlePlay(playerID string, cards []Card) {
	r.mu.Lock()
	if r.Game == nil || r.Game.Over {
		r.mu.Unlock()
		return
	}
	g := r.Game
	r.mu.Unlock()

	playerIdx := r.findPlayerIdx(playerID)
	if playerIdx == -1 {
		return
	}

	player := r.findPlayer(playerID)
	if player == nil {
		return
	}

	if g.CurrentIdx != playerIdx {
		player.SendMessage(Message{
			Type:   MsgPlayed,
			Reason: "还没轮到你",
		})
		return
	}

	ok, reason := g.PlayCards(playerIdx, cards)
	if !ok {
		player.SendMessage(Message{
			Type:   MsgPlayed,
			Reason: reason,
		})
		return
	}

	r.broadcastAll(Message{
		Type:     MsgPlayed,
		PlayerID: playerID,
		Cards:    cardToStrings(cards),
	})

	if winner := g.CheckWinner(); winner != "" {
		r.broadcastAll(Message{
			Type:   MsgGameOver,
			Winner: winner,
		})
		r.startNewGameWithDelay()
		return
	}

	g.NextTurn()
	r.notifyTurn()
}

func (r *Room) handlePass(playerID string) {
	r.mu.Lock()
	if r.Game == nil || r.Game.Over {
		r.mu.Unlock()
		return
	}
	g := r.Game
	r.mu.Unlock()

	playerIdx := r.findPlayerIdx(playerID)
	if playerIdx == -1 {
		return
	}

	if g.CurrentIdx != playerIdx {
		return
	}

	ok := g.Pass(playerIdx)
	if !ok {
		return
	}

	r.broadcastAll(Message{
		Type:     MsgPassed,
		PlayerID: playerID,
	})

	if winner := g.CheckWinner(); winner != "" {
		r.broadcastAll(Message{
			Type:   MsgGameOver,
			Winner: winner,
		})
		r.startNewGameWithDelay()
		return
	}

	g.NextTurn()
	r.notifyTurn()
}

func (r *Room) handleConnection(conn *websocket.Conn, playerID string) {
	defer r.RemovePlayer(playerID)

	for {
		_, msgData, err := conn.ReadMessage()
		if err != nil {
			log.Printf("玩家 %s 断开连接: %v", playerID, err)
			return
		}

		var msg Message
		if err := json.Unmarshal(msgData, &msg); err != nil {
			log.Printf("解析消息失败: %v", err)
			continue
		}

		switch msg.Type {
		case MsgPlay:
			cards := parseCardStrings(msg.Cards)
			r.handlePlay(playerID, cards)
		case MsgPass:
			r.handlePass(playerID)
		}
	}
}

func (r *Room) startNewGameWithDelay() {
	go func() {
		time.Sleep(1500 * time.Millisecond)
		r.checkAndStartGame()
	}()
}

// HandleNewConnection 当有新 WebSocket 连接时调用
func (r *Room) HandleNewConnection(conn *websocket.Conn) {
	id, ok := r.AddPlayer(conn)
	if !ok {
		conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"rejected"}`))
		conn.Close()
		return
	}

	// 通知加入成功
	player := r.findPlayer(id)
	player.SendMessage(Message{
		Type:     MsgJoined,
		PlayerID: id,
	})

	// 广播等待人数
	r.broadcastAll(Message{Type: MsgWait, Count: r.Count()})

	// 检查是否满 3 人
	r.checkAndStartGame()

	// 处理消息循环（阻塞直到断开连接）
	r.handleConnection(conn, id)
}

func (r *Room) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.Players)
}
