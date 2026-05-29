package mpulk

import (
	"context"
	"encoding/json"
	"fmt"
)

// Payment — отдельный платёж по договору.
type Payment struct {
	Date  FlexString `json:"date"`
	Value FlexString `json:"value"`
}

// Agreement — дополнительное соглашение к договору.
type Agreement struct {
	ID             FlexString `json:"id"`
	Status         FlexString `json:"status"`
	SignVariant    FlexString `json:"sign_variant"`
	Sides          FlexString `json:"sides"`
	Name           FlexString `json:"name"`
	Type           FlexString `json:"type"`
	Date           FlexString `json:"date"`
	File           FlexString `json:"file"`
	Reason         FlexString `json:"reason"`
	CodeSent       bool       `json:"code_sent"`
	CanSign        bool       `json:"can_sign"`
	SignedUser     bool       `json:"signed_user"`
	SignedUserDate FlexString `json:"signed_user_date"`
	SignedUserTime FlexString `json:"signed_user_time"`
}

// Contract — договор (об обучении или о проживании).
type Contract struct {
	ID         FlexString `json:"id"`
	Number     FlexString `json:"number"`
	Name       FlexString `json:"name"`
	Type       FlexString `json:"type"`
	Level      FlexString `json:"level"`
	Status1C   FlexString `json:"status1c"`
	Admission  FlexString `json:"admission"`
	Contragent FlexString `json:"contragent"`
	Student    FlexString `json:"student"`

	Sum             FlexString `json:"sum"`
	Balance         FlexString `json:"balance"`
	BalanceCurrDate FlexString `json:"balance_currdate"`
	LastPaymentDate FlexString `json:"lastPaymentDate"`
	Bill            FlexString `json:"bill"`
	BillNext        FlexString `json:"bill_next"`
	QRCurrent       FlexString `json:"qr_current"`
	QRTotal         FlexString `json:"qr_total"`

	CanSign        bool       `json:"can_sign"`
	SignText       FlexString `json:"sign_text"`
	SignVariant    FlexString `json:"sign_variant"`
	SignedUser     bool       `json:"signed_user"`
	SignedUserDate FlexString `json:"signed_user_date"`
	SignedUserTime FlexString `json:"signed_user_time"`

	StartDate   FlexString `json:"startDate"`
	EndDatePlan FlexString `json:"endDatePlan"`
	EndDateFact FlexString `json:"endDateFact"`
	CreateDate  FlexString `json:"createDate"`
	File        FlexString `json:"file"`

	Payments   []Payment   `json:"payments"`
	Agreements []Agreement `json:"agreements"`
}

// Payments — ответ getPayments: договоры об обучении и о проживании.
type Payments struct {
	Education []Contract `json:"education"`
	Dormitory []Contract `json:"dormitory"`
}

type paymentsResponse struct {
	Contracts Payments `json:"contracts"`
}

// GetPayments возвращает договоры пользователя и сведения о платежах
// (lk_api.php?getPayments).
func (c *Client) GetPayments(ctx context.Context) (*Payments, error) {
	raw, err := c.LKGet(ctx, "getPayments")
	if err != nil {
		return nil, err
	}
	var pr paymentsResponse
	if err := json.Unmarshal(raw, &pr); err != nil {
		return nil, fmt.Errorf("mpulk: parse payments: %w", err)
	}
	return &pr.Contracts, nil
}
