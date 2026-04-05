package main

import (
	"fmt"
	"sort"
)

type CardType int

const (
	TypeInvalid CardType = iota
	TypeSingle
	TypePair
	TypeTriplet
	TypeTripletOne
	TypeTripletTwo
	TypeStraight
	TypeDoubleStraight
	TypeAircraft
	TypeAircraftSingle
	TypeAircraftPair
	TypeBomb
	TypeRocket
)

func (t CardType) String() string {
	names := map[CardType]string{
		TypeInvalid:        "无效",
		TypeSingle:         "单张",
		TypePair:           "对子",
		TypeTriplet:        "三张",
		TypeTripletOne:     "三带一",
		TypeTripletTwo:     "三带二",
		TypeStraight:       "顺子",
		TypeDoubleStraight: "连对",
		TypeAircraft:       "飞机",
		TypeAircraftSingle: "飞机带单",
		TypeAircraftPair:   "飞机带对",
		TypeBomb:           "炸弹",
		TypeRocket:         "火箭",
	}
	if n, ok := names[t]; ok {
		return n
	}
	return "无效"
}

type PlayResult struct {
	Type   CardType
	Main   int
	Length int
}

type countMap map[int]int

func (m countMap) keys() []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func countCards(cards []Card) countMap {
	m := make(countMap)
	for _, c := range cards {
		m[int(c)]++
	}
	return m
}

func ParseCards(cards []Card) PlayResult {
	n := len(cards)
	if n == 0 {
		return PlayResult{Type: TypeInvalid}
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i] < cards[j] })

	// 1 单张
	if n == 1 {
		return PlayResult{Type: TypeSingle, Main: int(cards[0]), Length: 1}
	}
	// 2 张：对子 或 火箭
	if n == 2 {
		if cards[0] == cards[1] {
			return PlayResult{Type: TypePair, Main: int(cards[0]), Length: 2}
		}
		// 火箭
		if (cards[0] == SmallJoker && cards[1] == BigJoker) || (cards[0] == BigJoker && cards[1] == SmallJoker) {
			return PlayResult{Type: TypeRocket, Main: 18, Length: 2}
		}
		return PlayResult{Type: TypeInvalid}
	}

	counts := countCards(cards)
	keys := counts.keys()

	// 3 张：三不带
	if n == 3 && len(keys) == 1 {
		return PlayResult{Type: TypeTriplet, Main: keys[0], Length: 3}
	}

	// 4 张：炸弹 或 三带一
	if n == 4 {
		if len(keys) == 1 {
			return PlayResult{Type: TypeBomb, Main: keys[0], Length: 4}
		}
		if len(keys) == 2 {
			for _, k := range keys {
				if counts[k] == 3 {
					return PlayResult{Type: TypeTripletOne, Main: k, Length: 4}
				}
			}
		}
		return PlayResult{Type: TypeInvalid}
	}

	// 5 张：三带二 或 顺子
	if n == 5 {
		if len(keys) == 2 {
			for _, k := range keys {
				if counts[k] == 3 {
					other := keys[0] + keys[1] - k
					if counts[other] == 2 {
						return PlayResult{Type: TypeTripletTwo, Main: k, Length: 5}
					}
				}
			}
		}
		if isStraight(cards) {
			return PlayResult{Type: TypeStraight, Main: int(cards[n-1]), Length: n}
		}
		return PlayResult{Type: TypeInvalid}
	}

	// 连对
	if n >= 6 && n%2 == 0 && isDoubleStraight(cards) {
		return PlayResult{Type: TypeDoubleStraight, Main: int(cards[n-1]), Length: n}
	}

	// 飞机相关
	if result := parseAircraft(cards, counts); result.Type != TypeInvalid {
		return result
	}

	return PlayResult{Type: TypeInvalid}
}

func isStraight(cards []Card) bool {
	if len(cards) < 5 {
		return false
	}
	for i, c := range cards {
		if int(c) >= 15 {
			return false // 2 和王不能出现在顺子里
		}
		if i > 0 && int(cards[i-1])+1 != int(c) {
			return false
		}
	}
	return true
}

func isDoubleStraight(cards []Card) bool {
	if len(cards) < 6 || len(cards)%2 != 0 {
		return false
	}
	counts := countCards(cards)
	if len(counts) != len(cards)/2 {
		return false
	}
	keys := counts.keys()
	for _, k := range keys {
		if k >= 15 || counts[k] != 2 {
			return false
		}
	}
	for i := 1; i < len(keys); i++ {
		if keys[i] != keys[i-1]+1 {
			return false
		}
	}
	return true
}

func parseAircraft(cards []Card, counts countMap) PlayResult {
	// 找所有出现至少 3 次的值
	tripletVals := []int{}
	for k, v := range counts {
		if v >= 3 {
			tripletVals = append(tripletVals, k)
		}
	}
	if len(tripletVals) < 2 {
		return PlayResult{Type: TypeInvalid}
	}
	sort.Ints(tripletVals)

	// 不能有 2 或王
	for _, v := range tripletVals {
		if v >= 15 {
			return PlayResult{Type: TypeInvalid}
		}
	}

	// 找最长连续段
	maxStart, maxLen := 0, 0
	i := 0
	for i < len(tripletVals) {
		j := i + 1
		for j < len(tripletVals) && tripletVals[j] == tripletVals[j-1]+1 {
			j++
		}
		if j-i > maxLen {
			maxLen = j - i
			maxStart = i
		}
		i = j
	}
	if maxLen < 2 {
		return PlayResult{Type: TypeInvalid}
	}

	aircraftVals := tripletVals[maxStart : maxStart+maxLen]
	aircraftCount := maxLen * 3
	remainCount := len(cards) - aircraftCount

	// 纯飞机
	if remainCount == 0 {
		return PlayResult{Type: TypeAircraft, Main: aircraftVals[maxLen-1], Length: len(cards)}
	}

	// 飞机带单
	if remainCount == maxLen {
		if canAircraftWith(cards, counts, aircraftVals, 1) {
			return PlayResult{Type: TypeAircraftSingle, Main: aircraftVals[maxLen-1], Length: len(cards)}
		}
	}

	// 飞机带对
	if remainCount == maxLen*2 {
		if canAircraftWith(cards, counts, aircraftVals, 2) {
			return PlayResult{Type: TypeAircraftPair, Main: aircraftVals[maxLen-1], Length: len(cards)}
		}
	}

	return PlayResult{Type: TypeInvalid}
}

func canAircraftWith(cards []Card, counts countMap, aircraftVals []int, per int) bool {
	// 从 counts 中减去飞机的牌，看剩余是否合法
	useMap := make(countMap)
	for _, c := range cards {
		useMap[int(c)]++
	}
	for _, v := range aircraftVals {
		useMap[v] -= 3
	}
	remainKeys := useMap.keys()
	// 统计非零的牌
	nonZero := 0
	for _, k := range remainKeys {
		if useMap[k] > 0 {
			if useMap[k] > 2 {
				return false
			}
			if per == 2 && useMap[k] != 2 {
				return false // 带对时每张必须恰好 2 张
			}
			nonZero += useMap[k]
		}
	}
	if per == 1 && nonZero != len(aircraftVals) {
		return false
	}
	if per == 2 {
		pairCount := 0
		for _, k := range remainKeys {
			if useMap[k] == 2 {
				pairCount++
			}
		}
		if pairCount != len(aircraftVals) {
			return false
		}
	}
	return true
}

func CanBeat(newPlay, prevPlay PlayResult) bool {
	if prevPlay.Type == TypeInvalid {
		return newPlay.Type != TypeInvalid
	}
	if newPlay.Type == TypeRocket {
		return true
	}
	if newPlay.Type == TypeBomb {
		if prevPlay.Type != TypeBomb && prevPlay.Type != TypeRocket {
			return true
		}
		if prevPlay.Type == TypeBomb {
			return newPlay.Main > prevPlay.Main
		}
		return false
	}
	if newPlay.Type == prevPlay.Type && newPlay.Length == prevPlay.Length {
		return newPlay.Main > prevPlay.Main
	}
	return false
}

type Game struct {
	Players       [3]*Player
	DealerIdx     int
	CurrentIdx    int
	LastPlay      PlayResult
	LastPlayerIdx int
	SkipCount     int
	Started       bool
	Over          bool
}

func NewGame(players [3]*Player) *Game {
	deck := NewDeck()
	ShuffleDeck(deck)

	for i := 0; i < 3; i++ {
		players[i].Hand = make([]Card, 17)
		for j := 0; j < 17; j++ {
			players[i].Hand[j] = deck[i*17+j]
		}
		SortCards(players[i].Hand)
	}

	bottomCards := deck[51:]
	players[0].Hand = append(players[0].Hand, bottomCards...)
	SortCards(players[0].Hand)

	return &Game{
		Players:       players,
		DealerIdx:     0,
		CurrentIdx:    0,
		LastPlay:      PlayResult{Type: TypeInvalid},
		LastPlayerIdx: -1,
		SkipCount:     0,
		Started:       true,
	}
}

func (g *Game) PlayCards(playerIdx int, cards []Card) (bool, string) {
	if !g.validateCards(g.Players[playerIdx], cards) {
		return false, "所选牌不在手牌中"
	}

	result := ParseCards(cards)
	if result.Type == TypeInvalid {
		return false, "无效牌型"
	}

	// 先手（上家是 -1 或连续两家 pass 后）
	if g.LastPlayerIdx == -1 || g.SkipCount >= 2 {
		g.Players[playerIdx].RemoveCards(cards)
		g.LastPlay = result
		g.LastPlayerIdx = playerIdx
		g.SkipCount = 0
		return true, ""
	}

	if !CanBeat(result, g.LastPlay) {
		return false, fmt.Sprintf("打不过上一手（%s %d %d）", g.LastPlay.Type, g.LastPlay.Main, g.LastPlay.Length)
	}

	g.Players[playerIdx].RemoveCards(cards)
	g.LastPlay = result
	g.LastPlayerIdx = playerIdx
	g.SkipCount = 0
	return true, ""
}

func (g *Game) validateCards(player *Player, cards []Card) bool {
	remain := make([]Card, len(player.Hand))
	copy(remain, player.Hand)
	for _, c := range cards {
		found := false
		for i, r := range remain {
			if r == c {
				remain = append(remain[:i], remain[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (g *Game) Pass(playerIdx int) bool {
	if g.LastPlayerIdx == -1 || g.SkipCount >= 2 {
		return false
	}
	g.SkipCount++
	return true
}

func (g *Game) NextTurn() {
	g.CurrentIdx = (g.CurrentIdx + 1) % 3

	if g.SkipCount >= 2 {
		g.LastPlayerIdx = g.CurrentIdx // 最后出牌的人获得出牌权
		g.LastPlay = PlayResult{Type: TypeInvalid}
		g.SkipCount = 0
	}
}

func (g *Game) CheckWinner() string {
	for _, p := range g.Players {
		if p.HandCount() == 0 {
			return p.ID
		}
	}
	return ""
}
