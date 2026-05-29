package mpulk

import (
	"context"
	"encoding/json"
)

// DialogueOpponent — собеседник в диалоге.
type DialogueOpponent struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Name   string `json:"name"`
	Data   string `json:"data"`
	Avatar string `json:"avatar"`
}

// DialogueMessage — сообщение диалога.
type DialogueMessage struct {
	From           string            `json:"from"`
	HTML           string            `json:"html"`
	Text           string            `json:"text"`
	Files          []json.RawMessage `json:"files"`
	Datetime       string            `json:"datetime"`
	Readed         bool              `json:"readed"`
	ReadedOpponent bool              `json:"readed_opponent"`
}

// Dialogue — диалог из getMsgDialogues.
type Dialogue struct {
	ID          string           `json:"id"`
	Subject     string           `json:"subject"`
	Opponent    DialogueOpponent `json:"opponent"`
	LastMessage DialogueMessage  `json:"lastmessage"`
}

// GetDialogues возвращает список диалогов пользователя.
func (c *Client) GetDialogues(ctx context.Context) ([]Dialogue, error) {
	var out []Dialogue
	if err := c.lkGetJSON(ctx, "getMsgDialogues", "getMsgDialogues", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDialogueMessages возвращает сообщения диалога по его id (сырой JSON —
// структура не зафиксирована).
func (c *Client) GetDialogueMessages(ctx context.Context, dialogueID string) (json.RawMessage, error) {
	return c.LKGet(ctx, "getMessagesInDialogue="+dialogueID)
}

// GetGroupChat возвращает ссылку на групповой чат (getGroupChat).
func (c *Client) GetGroupChat(ctx context.Context) (string, error) {
	var out struct {
		Link string `json:"link"`
	}
	if err := c.lkGetJSON(ctx, "getGroupChat", "getGroupChat", &out); err != nil {
		return "", err
	}
	return out.Link, nil
}
