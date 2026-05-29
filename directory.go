package mpulk

import (
	"context"
	"net/url"
	"strconv"
)

// Page — постраничный ответ справочников lk_api.php (getGroups, getDivs,
// getStudents). Числовые поля сервер отдаёт строками — как есть.
type Page[T any] struct {
	Pages       string `json:"pages"`
	PerPage     string `json:"per_page"`
	CurrentPage string `json:"current_page"`
	Items       []T    `json:"items"`
}

// Student — запись студента в результатах поиска (getStudents).
type Student struct {
	ID      string `json:"id"`
	FIO     string `json:"fio"`
	Group   string `json:"group"`
	Faculty string `json:"faculty"`
	Avatar  string `json:"avatar"`
}

// GetGroups ищет учебные группы по подстроке query. perpage<=0 → по умолчанию.
func (c *Client) GetGroups(ctx context.Context, query string, page, perpage int) (*Page[string], error) {
	q := "getGroups=" + url.QueryEscape(query) + "&perpage=" + itoaDefault(perpage, 30) + "&page=" + itoaDefault(page, 1)
	var out Page[string]
	if err := c.lkGetJSON(ctx, q, "getGroups", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDivisions ищет подразделения по подстроке query.
func (c *Client) GetDivisions(ctx context.Context, query string, page int) (*Page[string], error) {
	q := "getDivs=" + url.QueryEscape(query) + "&page=" + itoaDefault(page, 1)
	var out Page[string]
	if err := c.lkGetJSON(ctx, q, "getDivs", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetStudents ищет студентов. search/group могут быть пустыми.
func (c *Client) GetStudents(ctx context.Context, search, group string, page, perpage int) (*Page[Student], error) {
	q := "getStudents&search=" + url.QueryEscape(search) +
		"&group=" + url.QueryEscape(group) +
		"&page=" + itoaDefault(page, 1) +
		"&perpage=" + itoaDefault(perpage, 30)
	var out Page[Student]
	if err := c.lkGetJSON(ctx, q, "getStudents", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func itoaDefault(v, def int) string {
	if v <= 0 {
		v = def
	}
	return strconv.Itoa(v)
}
