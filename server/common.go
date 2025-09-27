package main

import (
	"fmt"
	"time"
)

type Message struct {
	Time    time.Time
	From    string
	Content string
}

func (m Message) String() string {
	return fmt.Sprintf("[%s][%s]: %s", m.Time.Format("2006-01-02 15:04:05"), m.From, m.Content)
}
