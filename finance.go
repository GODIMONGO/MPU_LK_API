package mpulk

import (
	"context"
	"encoding/json"
)

// BankCards — ответ getBankCards: список карт и условия выбора.
type BankCards struct {
	PEPAccepted bool              `json:"pep_accepted"`
	CanSelect   bool              `json:"can_select"`
	Comment     FlexString        `json:"comment"`
	Cards       []json.RawMessage `json:"cards"`
}

// GetBankCards возвращает банковские карты пользователя для выплат.
func (c *Client) GetBankCards(ctx context.Context) (*BankCards, error) {
	var out BankCards
	if err := c.lkGetJSON(ctx, "getBankCards", "getBankCards", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UsedBank — выбранный пользователем банк для выплат (getUsedBank).
type UsedBank struct {
	File           FlexString `json:"file"`
	AdditionalBank FlexString `json:"additionalBank"`
	CreatedAt      FlexString `json:"createdAt"`
}

// GetUsedBank возвращает информацию о выбранном банке.
func (c *Client) GetUsedBank(ctx context.Context) ([]UsedBank, error) {
	var out []UsedBank
	if err := c.lkGetJSON(ctx, "getUsedBank", "getUsedBank", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ArrearsItem — элемент графика задолженности (getArrearsGraph).
type ArrearsItem struct {
	Name    FlexString        `json:"name"`
	File    FlexString        `json:"file"`
	Subdivs []json.RawMessage `json:"subdivs"`
}

// GetArrearsGraph возвращает график задолженности по подразделениям.
func (c *Client) GetArrearsGraph(ctx context.Context) ([]ArrearsItem, error) {
	var out []ArrearsItem
	if err := c.lkGetJSON(ctx, "getArrearsGraph", "getArrearsGraph", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// TaxCertPayment — платёж в составе налоговой справки.
type TaxCertPayment struct {
	ContractNumber string `json:"contractNumber"`
	ContractGUID   string `json:"contractGuid"`
	PaymentDate    string `json:"paymentDate"`
	Summ           string `json:"summ"`
	Signatory      string `json:"signatory"`
	VersionType    string `json:"versionType"`
	VersionDate    string `json:"versionDate"`
	Payer          string `json:"payer"`
	PaymentGUID    string `json:"paymentGuid"`
	RequestFIO     string `json:"requestFIO"`
	RequestDate    string `json:"requestDate"`
}

// TaxCertContract — договор в составе налоговой справки.
type TaxCertContract struct {
	ContractGUID   string `json:"contractGuid"`
	ContractNumber string `json:"contractNumber"`
	ContractDate   string `json:"contractDate"`
}

// TaxCert — налоговая справка об оплате обучения (getTaxCert).
type TaxCert struct {
	ID               string `json:"id"`
	Student          string `json:"student"`
	CertDate         string `json:"cert_date"`
	Year             string `json:"year"`
	Summ             string `json:"summ"`
	IsFullTime       bool   `json:"is_full_time"`
	StudentIsPayer   bool   `json:"student_is_payer"`
	Payer            string `json:"payer"`
	Number           string `json:"number"`
	Correction       string `json:"correction"`
	Signatory        string `json:"signatory"`
	CertFile         string `json:"cert_file"`
	CertFileStamp    string `json:"cert_file_stamp"`
	CertFileSign     string `json:"cert_file_sign"`
	CertFileWithSign string `json:"cert_file_with_sign"`

	Payments  []TaxCertPayment  `json:"payments"`
	Contracts []TaxCertContract `json:"contracts"`
}

// GetTaxCerts возвращает налоговые справки об оплате обучения.
func (c *Client) GetTaxCerts(ctx context.Context) ([]TaxCert, error) {
	var out []TaxCert
	if err := c.lkGetJSON(ctx, "getTaxCert", "getTaxCert", &out); err != nil {
		return nil, err
	}
	return out, nil
}
