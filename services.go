package mpulk

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
)

// APIGetJSON выполняет GET к сервису api.mospolytech.ru и декодирует JSON-ответ
// в out (может быть nil, если тело не нужно). service — одна из констант
// Service* (например, ServicePhysEd), path — путь внутри сервиса (например,
// "/student" или ""). Авторизация (Bearer) и авто-refresh при 401 берутся из
// DoAPI.
//
// Это типобезопасная обёртка над DoAPI для сервисов, под которые в библиотеке
// пока нет специальных методов. Перечень сервисов и путей — в API.md.
func (c *Client) APIGetJSON(ctx context.Context, service, path string, out any) error {
	return c.apiJSON(ctx, http.MethodGet, service, path, nil, out)
}

// APIPostJSON выполняет POST с JSON-телом body (может быть nil) к сервису
// api.mospolytech.ru и декодирует ответ в out (может быть nil). См. APIGetJSON.
//
// ВНИМАНИЕ: POST к сервисам может изменять состояние аккаунта — используйте
// осознанно.
func (c *Client) APIPostJSON(ctx context.Context, service, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	return c.apiJSON(ctx, http.MethodPost, service, path, r, out)
}

func (c *Client) apiJSON(ctx context.Context, method, service, path string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.apiBaseURL+service+path, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.DoAPI(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{Op: service + path, StatusCode: resp.StatusCode, Body: string(raw)}
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return &APIError{Op: service + path, StatusCode: resp.StatusCode, Body: string(raw)}
	}
	return nil
}
