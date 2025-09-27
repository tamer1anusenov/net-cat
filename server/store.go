package main

import "sync"

type History struct {
	messages []Message
	mtx      sync.RWMutex
}

func NewHistory() *History {
	return &History{
		messages: []Message{},
	}
}

func (h *History) Add(m Message) {
	h.mtx.Lock()
	defer h.mtx.Unlock()
	h.messages = append(h.messages, m)
}

func (h *History) GetAll() []Message {
	h.mtx.RLock()
	defer h.mtx.RUnlock()
	cpy := make([]Message, len(h.messages))
	copy(cpy, h.messages)
	return cpy
}
