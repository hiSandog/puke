let ws = null;
let myId = '';
let isMyTurn = false;
let myCards = [];
let otherPlayers = {};
let selectedCards = new Set();
let lastPlayedCards = {};

const connectBtn = document.getElementById('connectBtn');
const statusText = document.getElementById('statusText');
const connectScreen = document.getElementById('connectScreen');
const gameScreen = document.getElementById('gameScreen');
const myHandEl = document.getElementById('myHand');
const actionsEl = document.getElementById('actions');
const turnIndicator = document.getElementById('turnIndicator');
const playArea = document.getElementById('playArea');
const dealerBadge = document.getElementById('dealerBadge');
const playBtn = document.getElementById('playBtn');
const passBtn = document.getElementById('passBtn');

const WS_URL = 'ws://localhost:3000/ws';

connectBtn.addEventListener('click', connect);
playBtn.addEventListener('click', playCards);
passBtn.addEventListener('click', passTurn);

function connect() {
  ws = new WebSocket(WS_URL);

  ws.onopen = () => {
    statusText.textContent = '已连接，等待其他玩家...';
  };

  ws.onmessage = (event) => {
    const msg = JSON.parse(event.data);
    handleMessage(msg);
  };

  ws.onclose = () => {
    statusText.textContent = '连接断开';
    gameScreen.classList.add('hidden');
    connectScreen.classList.remove('hidden');
  };

  ws.onerror = () => {
    statusText.textContent = '连接失败，请检查服务器是否启动';
  };
}

function handleMessage(msg) {
  switch (msg.type) {
    case 'joined':
      myId = msg.playerId;
      statusText.textContent = `加入成功，你是 ${myId}，等待其他玩家...`;
      break;

    case 'rejected':
      statusText.textContent = '房间已满，拒绝加入';
      break;

    case 'wait':
      statusText.textContent = `等待中... 当前 ${msg.count}/3`;
      break;

    case 'game_start':
      startGame(msg);
      break;

    case 'turn':
      setTurn(msg.currentPlayer);
      break;

    case 'played':
      handlePlayed(msg);
      break;

    case 'passed':
      handlePassed(msg);
      break;

    case 'update':
      updateOtherCardCount(msg.playerId, msg.count);
      break;

    case 'game_over':
      alert(`游戏结束！赢家是 ${msg.winner}`);
      break;
  }
}

function startGame(msg) {
  connectScreen.classList.add('hidden');
  gameScreen.classList.remove('hidden');

  myCards = msg.cards;
  selectedCards.clear();
  otherPlayers = {};

  if (msg.isDealer) {
    dealerBadge.classList.remove('hidden');
  } else {
    dealerBadge.classList.add('hidden');
  }

  renderMyHand();
  updatePlayerList();
}

function renderMyHand() {
  myHandEl.innerHTML = '';
  myCards.forEach((cardText, idx) => {
    const cardEl = document.createElement('div');
    cardEl.className = 'card';
    cardEl.textContent = cardText;

    if (isRedCard(cardText)) {
      cardEl.classList.add('red');
    }

    if (selectedCards.has(idx)) {
      cardEl.classList.add('selected');
    }

    cardEl.addEventListener('click', () => {
      if (!isMyTurn) return;
      if (selectedCards.has(idx)) {
        selectedCards.delete(idx);
      } else {
        selectedCards.add(idx);
      }
      renderMyHand();
    });

    myHandEl.appendChild(cardEl);
  });
}

function isRedCard(cardText) {
  return ['🃏大', '🃏小', '2', 'A', 'K', 'Q', 'J'].some(c => cardText.startsWith(c));
}

function setTurn(currentPlayer) {
  isMyTurn = (currentPlayer === myId);
  if (isMyTurn) {
    turnIndicator.textContent = '🟢 轮到你出牌了';
    actionsEl.classList.remove('hidden');
  } else {
    turnIndicator.textContent = `⏳ ${currentPlayer} 正在出牌...`;
    actionsEl.classList.add('hidden');
  }
}

function updateOtherCardCount(playerId, count) {
  if (playerId === myId) return;
  otherPlayers[playerId] = count;

  // 更新显示
  const others = Object.entries(otherPlayers);
  others.forEach(([id, cnt], i) => {
    const el = document.getElementById(`player${i}`);
    if (el) {
      el.querySelector('.player-name').textContent = id;
      el.querySelector('.card-count span').textContent = cnt;
    }
  });
}

function updatePlayerList() {
  const others = Object.entries(otherPlayers);
  while (others.length < 2) {
    others.push(['', 0]);
  }
  others.slice(0, 2).forEach(([id, cnt], i) => {
    const el = document.getElementById(`player${i}`);
    if (el) {
      el.querySelector('.player-name').textContent = id || '等待中...';
      el.querySelector('.card-count span').textContent = cnt;
    }
  });
}

function handlePlayed(msg) {
  if (msg.reason) {
    // 出牌失败，显示原因
    turnIndicator.textContent = `❌ ${msg.reason}`;
    return;
  }

  lastPlayedCards[msg.playerId] = msg.cards.join(' ');

  // 如果是我出的牌，更新本地手牌
  if (msg.playerId === myId) {
    // cards 从 myCards 中移除
    msg.cards.forEach(toRemove => {
      const idx = myCards.findIndex(c => c === toRemove);
      if (idx !== -1) {
        myCards.splice(idx, 1);
      }
    });
    selectedCards.clear();
    renderMyHand();
  }

  renderPlayArea();
}

function handlePassed(msg) {
  turnIndicator.textContent = `${msg.playerId} 选择不出`;
  delete lastPlayedCards[msg.playerId];
  renderPlayArea();
}

function renderPlayArea() {
  playArea.innerHTML = '';
  Object.entries(lastPlayedCards).forEach(([id, cards]) => {
    const row = document.createElement('div');
    row.className = 'play-row';
    row.innerHTML = `
      <div class="player-label">${id}</div>
      <div class="cards-displayed">${cards}</div>
    `;
    playArea.appendChild(row);
  });
}

function playCards() {
  if (!isMyTurn || selectedCards.size === 0) return;

  const selectedArray = Array.from(selectedCards).sort((a, b) => a - b);
  const cardsToSend = selectedArray.map(idx => myCards[idx]);

  ws.send(JSON.stringify({
    type: 'play',
    cards: cardsToSend
  }));
}

function passTurn() {
  if (!isMyTurn) return;
  ws.send(JSON.stringify({ type: 'pass' }));
}
