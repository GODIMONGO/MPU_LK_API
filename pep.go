package mpulk

import (
	"context"
	"encoding/json"
)

// PEPStatus — статус простой электронной подписи (lk_api.php?getPEPStatus).
type PEPStatus struct {
	Status   bool       `json:"status"` // подписана ли оферта ПЭП
	Date     FlexString `json:"date"`
	Time     FlexString `json:"time"`
	Login    FlexString `json:"login"`
	FIO      FlexString `json:"fio"`
	Phone    FlexString `json:"phone"`
	Email    FlexString `json:"email"`
	PassSer  FlexString `json:"passSer"`
	PassNum  FlexString `json:"passNum"`
	PassDiv  FlexString `json:"passDiv"`
	PassDate FlexString `json:"passDate"`
	BDate    FlexString `json:"bdate"`
	File     FlexString `json:"file"`

	// Clients — связанные плательщики (для договоров с третьими лицами).
	Clients []json.RawMessage `json:"clients"`
}

// GetPEPStatus возвращает статус простой электронной подписи пользователя.
func (c *Client) GetPEPStatus(ctx context.Context) ([]PEPStatus, error) {
	var out []PEPStatus
	if err := c.lkGetJSON(ctx, "getPEPStatus", "getPEPStatus", &out); err != nil {
		return nil, err
	}
	return out, nil
}
