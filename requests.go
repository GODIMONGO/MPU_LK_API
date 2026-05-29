package mpulk

import (
	"context"
	"encoding/json"
)

// FileRef — ссылка на файл.
type FileRef struct {
	URL   string `json:"url"`
	FName string `json:"fname"`
}

// AppRequest — поданная заявка/обращение (getAppRequests).
type AppRequest struct {
	ID              string            `json:"id"`
	Num             string            `json:"num"`
	Subject         string            `json:"subject"`
	Description     string            `json:"description"`
	ResponseDiv     string            `json:"response_div"`
	ResponseContact string            `json:"response_contact"`
	Comment         string            `json:"comment"`
	CanDelete       bool              `json:"can_delete"`
	Status          string            `json:"status"`
	Raiting         string            `json:"raiting"`
	StatusUpdate    string            `json:"status_update"`
	FilesInput      []json.RawMessage `json:"files_input"`
	FilesOutput     []FileRef         `json:"files_output"`
	Created         string            `json:"created"`
}

// GetAppRequests возвращает поданные заявки/обращения пользователя.
func (c *Client) GetAppRequests(ctx context.Context) ([]AppRequest, error) {
	var out []AppRequest
	if err := c.lkGetJSON(ctx, "getAppRequests", "getAppRequests", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AdminLinks — наборы админских ссылок/разделов (getAdminLinks).
type AdminLinks struct {
	Agreements []json.RawMessage `json:"agreements"`
	Accepts    []json.RawMessage `json:"accepts"`
	CheckData  []json.RawMessage `json:"checkdata"`
	PhoneBook  []json.RawMessage `json:"phonebook"`
	DPO        []json.RawMessage `json:"DPO"`
	BankCards  []json.RawMessage `json:"bank_cards"`
	MonPoll    []json.RawMessage `json:"mon_poll"`
}

// GetAdminLinks возвращает доступные пользователю админские разделы.
func (c *Client) GetAdminLinks(ctx context.Context) (*AdminLinks, error) {
	var out AdminLinks
	if err := c.lkGetJSON(ctx, "getAdminLinks", "getAdminLinks", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AppOrder — приказ в данных заявления (getAppData).
type AppOrder struct {
	Number   string `json:"number"`
	Date     string `json:"date"`
	Name     string `json:"name"`
	Reason   string `json:"reason"`
	Comment  string `json:"comment"`
	FullName string `json:"fullname"`
}

// Division — подразделение.
type Division struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
}

// AppData — данные пользователя для форм заявлений (getAppData).
type AppData struct {
	GUIDPerson    string            `json:"guid_person"`
	PEPStatus     bool              `json:"PEP_status"`
	Birthday      string            `json:"birthday"`
	SNILS         string            `json:"snils"`
	HasHostel     bool              `json:"has_hostel"`
	HostelNum     string            `json:"hostel_num"`
	HostelRoom    string            `json:"hostel_room"`
	PassSer       string            `json:"passSer"`
	PassNum       string            `json:"passNum"`
	PassDiv       string            `json:"passDiv"`
	PassDate      string            `json:"passDate"`
	LearnStatus   string            `json:"learn_status"`
	SpecialtyCode string            `json:"specialty_code"`
	SpecialtyName string            `json:"specialty_name"`
	Orders        []AppOrder        `json:"orders"`
	Contracts     []json.RawMessage `json:"contracts"`
	DivisionsAll  []Division        `json:"divisions_all"`
	DivisionsCrs  []Division        `json:"divisions_crs"`
}

// GetAppData возвращает персональные данные для заполнения заявлений.
func (c *Client) GetAppData(ctx context.Context) (*AppData, error) {
	var out AppData
	if err := c.lkGetJSON(ctx, "getAppData", "getAppData", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Document — документ из списка getDocList.
type Document struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Date    string `json:"date"`
	Number  string `json:"number"`
	Type    string `json:"type"`
	Link    string `json:"link"`
	Viewed  bool   `json:"viewed"`
	Ignored bool   `json:"ignored"`
	CanView bool   `json:"can_view"`
}

// GetDocList возвращает список документов пользователя (getDocList).
func (c *Client) GetDocList(ctx context.Context) ([]Document, error) {
	var out []Document
	if err := c.lkGetJSON(ctx, "getDocList", "getDocList", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Alert — объявление/оповещение (getAlerts).
type Alert struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Date    string `json:"date"`
	Time    string `json:"time"`
}

// GetAlerts возвращает объявления/оповещения.
func (c *Client) GetAlerts(ctx context.Context) ([]Alert, error) {
	var out []Alert
	if err := c.lkGetJSON(ctx, "getAlerts", "getAlerts", &out); err != nil {
		return nil, err
	}
	return out, nil
}
