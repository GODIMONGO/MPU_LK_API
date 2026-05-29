package mpulk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// LKGet выполняет произвольный GET-запрос к legacy-API lk_api.php и возвращает
// сырое тело ответа. Это «escape hatch» для действий, под которые в библиотеке
// нет типизированной обёртки (полный список — в API.md).
//
// Аргумент query — строка query-параметров БЕЗ ведущего "?" и БЕЗ token,
// например:
//
//	"getSchedule&session=1"
//	"getDivs=" + url.QueryEscape(name) + "&page=1"
//
// Токен добавляется автоматически как "&token=<token>". Он подставляется как
// есть, без повторного URL-кодирования: сервер отдаёт его уже percent-encoded,
// и фронтенд вставляет его в URL без изменений — поступаем так же.
//
// Требует предварительного Login (иначе ErrNotAuthenticated). Параметр op
// влияет только на текст *APIError.
func (c *Client) LKGet(ctx context.Context, query string) (json.RawMessage, error) {
	return c.lkRequest(ctx, http.MethodGet, query, "", nil)
}

// LKPostForm выполняет POST-запрос к lk_api.php с телом
// application/x-www-form-urlencoded. См. LKGet про формат query и токен.
//
// ВНИМАНИЕ: многие POST-действия (changeEmail, signAgreement, saveAppData,
// newMessage и т. п.) ИЗМЕНЯЮТ состояние реального аккаунта или отправляют
// сообщения. Используйте осознанно.
func (c *Client) LKPostForm(ctx context.Context, query string, form url.Values) (json.RawMessage, error) {
	var body string
	if form != nil {
		body = form.Encode()
	}
	return c.lkRequest(ctx, http.MethodPost, query, "application/x-www-form-urlencoded;charset=UTF-8", strings.NewReader(body))
}

// lkGetJSON выполняет LKGet и декодирует ответ в out. Пустое тело (некоторые
// действия, напр. getContactData, отдают пустую строку при отсутствии данных)
// трактуется как «нет данных»: out остаётся нулевым, ошибка не возвращается.
func (c *Client) lkGetJSON(ctx context.Context, query, op string, out any) error {
	raw, err := c.LKGet(ctx, query)
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return &APIError{Op: op, StatusCode: http.StatusOK, Body: string(raw)}
	}
	return nil
}

// lkRequest — общая реализация запроса к lk_api.php с подстановкой токена.
func (c *Client) lkRequest(ctx context.Context, method, query, contentType string, body io.Reader) (json.RawMessage, error) {
	c.mu.RLock()
	token := c.tokens.Token
	c.mu.RUnlock()
	if token == "" {
		return nil, ErrNotAuthenticated
	}

	u := c.lkBaseURL + "/lk_api.php?"
	if query != "" {
		u += query + "&"
	}
	u += "token=" + token

	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: "lk_api", StatusCode: resp.StatusCode, Body: string(raw)}
	}
	return json.RawMessage(raw), nil
}
