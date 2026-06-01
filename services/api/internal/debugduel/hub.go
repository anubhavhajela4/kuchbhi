package debugduel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*client
}

type client struct {
	userID string
	conn   *websocket.Conn
	send   chan MatchEvent
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]*client)}
}

func (h *Hub) Register(userID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if existing, ok := h.clients[userID]; ok {
		_ = existing.conn.Close()
		close(existing.send)
	}
	cl := &client{userID: userID, conn: conn, send: make(chan MatchEvent, 16)}
	h.clients[userID] = cl
	go cl.writeLoop(h)
}

func (h *Hub) Unregister(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if existing, ok := h.clients[userID]; ok {
		delete(h.clients, userID)
		_ = existing.conn.Close()
		close(existing.send)
	}
}

func (h *Hub) Send(userID string, event MatchEvent) {
	h.mu.RLock()
	cl := h.clients[userID]
	h.mu.RUnlock()
	if cl == nil {
		return
	}
	select {
	case cl.send <- event:
	default:
		go func() { cl.send <- event }()
	}
}

func (c *client) writeLoop(h *Hub) {
	for event := range c.send {
		payload, err := json.Marshal(event)
		if err != nil {
			continue
		}
		if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			h.Unregister(c.userID)
			return
		}
	}
}

func newEvent(eventType string, matchID string, data any) MatchEvent {
	now := time.Now().UTC()
	return MatchEvent{Type: eventType, MatchID: matchID, EventID: fmt.Sprintf("%s-%d", eventType, now.UnixNano()), TS: now, Data: data}
}
