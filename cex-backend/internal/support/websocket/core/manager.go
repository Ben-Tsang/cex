package core

import (
	"cex_backend/internal/support/auth"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Manager struct {
	mu      sync.RWMutex
	topics  map[string]map[*websocket.Conn]bool
	users   map[uint64]map[*websocket.Conn]bool
	writers map[*websocket.Conn]*sync.Mutex
}

func NewManager() *Manager {
	return &Manager{
		topics:  make(map[string]map[*websocket.Conn]bool),
		users:   make(map[uint64]map[*websocket.Conn]bool),
		writers: make(map[*websocket.Conn]*sync.Mutex),
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (m *Manager) Handle(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	m.registerConn(conn)

	if token := c.Query("token"); token != "" {
		if claims, err := auth.ParseToken(token); err == nil && claims != nil {
			m.BindUser(claims.UserID, conn)
		}
	}
	if userID, _ := strconv.ParseUint(c.Query("userId"), 10, 64); userID > 0 {
		m.BindUser(userID, conn)
	}
	if topic := c.Query("topic"); topic != "" {
		m.Subscribe(topic, conn)
	}
	go m.readLoop(conn)
}

func (m *Manager) registerConn(conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writers[conn] = &sync.Mutex{}
}

func (m *Manager) readLoop(conn *websocket.Conn) {
	defer m.remove(conn)
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		m.handleMessage(conn, message)
	}
}

type clientMessage struct {
	Event string `json:"event"`
	Data  struct {
		Op     string   `json:"op"`
		Topics []string `json:"topics"`
	} `json:"data"`
}

func (m *Manager) handleMessage(conn *websocket.Conn, message []byte) {
	var msg clientMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		return
	}
	if msg.Event != "subscribe" {
		return
	}
	switch msg.Data.Op {
	case "subscribe":
		for _, topic := range msg.Data.Topics {
			if topic != "" {
				m.Subscribe(topic, conn)
			}
		}
	case "unsubscribe":
		for _, topic := range msg.Data.Topics {
			if topic != "" {
				m.Unsubscribe(topic, conn)
			}
		}
	}
}

func (m *Manager) Subscribe(topic string, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.topics[topic] == nil {
		m.topics[topic] = make(map[*websocket.Conn]bool)
	}
	m.topics[topic][conn] = true
}

func (m *Manager) Unsubscribe(topic string, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.topics[topic] == nil {
		return
	}
	delete(m.topics[topic], conn)
	if len(m.topics[topic]) == 0 {
		delete(m.topics, topic)
	}
}

func (m *Manager) BindUser(userID uint64, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.users[userID] == nil {
		m.users[userID] = make(map[*websocket.Conn]bool)
	}
	m.users[userID][conn] = true
}

func (m *Manager) Broadcast(topic string, data []byte) {
	m.mu.RLock()
	type target struct {
		conn *websocket.Conn
		mu   *sync.Mutex
	}
	targets := make([]target, 0, len(m.topics[topic]))
	for conn := range m.topics[topic] {
		targets = append(targets, target{conn: conn, mu: m.writers[conn]})
	}
	m.mu.RUnlock()
	for _, item := range targets {
		m.write(item.conn, item.mu, data)
	}
}

func (m *Manager) PushToUser(userID uint64, data []byte) {
	m.mu.RLock()
	type target struct {
		conn *websocket.Conn
		mu   *sync.Mutex
	}
	targets := make([]target, 0, len(m.users[userID]))
	for conn := range m.users[userID] {
		targets = append(targets, target{conn: conn, mu: m.writers[conn]})
	}
	m.mu.RUnlock()
	for _, item := range targets {
		m.write(item.conn, item.mu, data)
	}
}

func (m *Manager) write(conn *websocket.Conn, mu *sync.Mutex, data []byte) {
	if conn == nil || mu == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	_ = conn.WriteMessage(websocket.TextMessage, data)
}

func (m *Manager) remove(conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, conns := range m.topics {
		delete(conns, conn)
	}
	for _, conns := range m.users {
		delete(conns, conn)
	}
	delete(m.writers, conn)
	_ = conn.Close()
}
