package mpulk

import (
	"context"
	"encoding/json"
	"fmt"
)

// Notification — уведомление пользователя (lk_api.php?getNotifications).
type Notification struct {
	ID    FlexString `json:"id"`
	Type  FlexString `json:"type"`
	Title FlexString `json:"title"`
	Text  FlexString `json:"text"`
}

// GetNotifications возвращает список уведомлений пользователя.
func (c *Client) GetNotifications(ctx context.Context) ([]Notification, error) {
	raw, err := c.LKGet(ctx, "getNotifications")
	if err != nil {
		return nil, err
	}
	var ns []Notification
	if err := json.Unmarshal(raw, &ns); err != nil {
		return nil, fmt.Errorf("mpulk: parse notifications: %w", err)
	}
	return ns, nil
}
