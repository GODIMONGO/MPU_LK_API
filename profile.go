package mpulk

import (
	"context"
	"encoding/json"
)

// FamilyContacts — контакты семьи (getFamilyContacts).
type FamilyContacts struct {
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	MPhone   string `json:"m_phone"` // мать
	MFIO     string `json:"m_fio"`
	MJob     string `json:"m_job"`
	FPhone   string `json:"f_phone"` // отец
	FFIO     string `json:"f_fio"`
	FJob     string `json:"f_job"`
	Relative string `json:"relative"` // иной родственник
	RPhone   string `json:"r_phone"`
	RFIO     string `json:"r_fio"`
	RJob     string `json:"r_job"`
}

// GetFamilyContacts возвращает контакты семьи.
func (c *Client) GetFamilyContacts(ctx context.Context) (*FamilyContacts, error) {
	var out FamilyContacts
	if err := c.lkGetJSON(ctx, "getFamilyContacts", "getFamilyContacts", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetContactData возвращает контактные данные пользователя (getContactData).
// Может вернуть пустой результат (nil), если данные отсутствуют.
func (c *Client) GetContactData(ctx context.Context) (json.RawMessage, error) {
	return c.LKGet(ctx, "getContactData")
}

// GetChildren возвращает сведения о детях (getChildren). Может быть пустым.
func (c *Client) GetChildren(ctx context.Context) (json.RawMessage, error) {
	return c.LKGet(ctx, "getChildren")
}

// ProjectActivity — сведения о проектной деятельности и рейтинге (PDinfo).
type ProjectActivity struct {
	Year                 string `json:"year"`
	Semester             string `json:"semestr"`
	Raiting              string `json:"raiting"`
	Project              string `json:"project"`
	Subproject           string `json:"subproject"`
	ProjectTheme         string `json:"project_theme"`
	ProjectInfo          string `json:"project_info"`
	Curator              string `json:"curator"`
	LastSemestrBalls     string `json:"last_semestr_balls"`
	LastSemestrResult    string `json:"last_semestr_result"`
	Arrear               string `json:"arrear"`
	CurrentAtt1          string `json:"current_att1"`
	CurrentAtt2          string `json:"current_att2"`
	CurrentAttMid        string `json:"current_att_mid"`
	CurrentSemestrBalls  string `json:"current_semestr_balls"`
	CurrentSemestrResult string `json:"current_semestr_result"`
	ArrearBalls          string `json:"arrear_balls"`
	ArrearResult         string `json:"arrear_result"`
}

// GetProjectActivity возвращает данные о проектной деятельности (PDinfo).
func (c *Client) GetProjectActivity(ctx context.Context) (*ProjectActivity, error) {
	var out ProjectActivity
	if err := c.lkGetJSON(ctx, "PDinfo", "PDinfo", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetGroups4ChangeGroup возвращает группы, доступные для смены учебной группы.
func (c *Client) GetGroups4ChangeGroup(ctx context.Context) ([]string, error) {
	var out []string
	if err := c.lkGetJSON(ctx, "getGroups4ChangeGroup", "getGroups4ChangeGroup", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MedicalCertificateRequest — статус заявки на медсправку для физкультуры
// (getRequestMedicalCertificate).
type MedicalCertificateRequest struct {
	AlreadySent bool   `json:"already_sent"`
	SentDate    string `json:"sent_date"`
	SentTime    string `json:"sent_time"`
	IsAvailable bool   `json:"is_avaliable"`
	ErrorText   string `json:"error_text"`
}

// GetMedicalCertificateRequest возвращает статус заявки на медсправку.
func (c *Client) GetMedicalCertificateRequest(ctx context.Context) (*MedicalCertificateRequest, error) {
	var out MedicalCertificateRequest
	if err := c.lkGetJSON(ctx, "getRequestMedicalCertificate", "getRequestMedicalCertificate", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// HighComfortRequest — статус заявки на повышенный комфорт в общежитии
// (getRequestHighComfort).
type HighComfortRequest struct {
	FIO         string `json:"fio"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	AlreadySent bool   `json:"already_sent"`
	IsAvailable bool   `json:"is_avaliable"`
	ErrorText   string `json:"error_text"`
}

// GetHighComfortRequest возвращает статус заявки на повышенный комфорт.
func (c *Client) GetHighComfortRequest(ctx context.Context) (*HighComfortRequest, error) {
	var out HighComfortRequest
	if err := c.lkGetJSON(ctx, "getRequestHighComfort", "getRequestHighComfort", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DPORequest — заявка на программу ДПО (getDPORequest).
type DPORequest struct {
	CanSelect   bool   `json:"can_select"`
	ProgName    string `json:"prog_name"`
	ProgID      string `json:"prog_id"`
	AppFile     string `json:"app_file"`
	ContrFile   string `json:"contr_file"`
	Created     string `json:"created"`
	PEPAccepted bool   `json:"pep_accepted"`
	Comment     string `json:"comment"`
}

// GetDPORequest возвращает текущую заявку на программу ДПО.
func (c *Client) GetDPORequest(ctx context.Context) (*DPORequest, error) {
	var out DPORequest
	if err := c.lkGetJSON(ctx, "getDPORequest", "getDPORequest", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDPOPrograms возвращает доступные программы ДПО (сырой JSON — у тестовой
// учётной записи список пуст, структура не зафиксирована).
func (c *Client) GetDPOPrograms(ctx context.Context) (json.RawMessage, error) {
	return c.LKGet(ctx, "getDPOPrograms")
}
