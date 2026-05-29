package mpulk

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
)

type reissueRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type reissueResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// RefreshToken обновляет JWT через api.mospolytech.ru/auth/token/reissue,
// используя сохранённый refresh-токен, и записывает новую пару в клиент.
//
// Возвращает ErrNoRefreshToken, если refresh-токен отсутствует.
func (c *Client) RefreshToken(ctx context.Context) error {
	c.mu.RLock()
	refresh := c.tokens.JWTRefresh
	c.mu.RUnlock()
	if refresh == "" {
		return ErrNoRefreshToken
	}

	payload, err := json.Marshal(reissueRequest{RefreshToken: refresh})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.apiBaseURL+"/auth/token/reissue", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return &APIError{Op: "token/reissue", StatusCode: resp.StatusCode, Body: string(body)}
	}

	var rr reissueResponse
	if err := json.Unmarshal(body, &rr); err != nil || rr.AccessToken == "" {
		return &APIError{Op: "token/reissue", StatusCode: resp.StatusCode, Body: string(body)}
	}

	c.mu.Lock()
	c.tokens.JWT = rr.AccessToken
	c.tokens.JWTRefresh = rr.RefreshToken
	c.mu.Unlock()

	return nil
}

// DoAPI выполняет произвольный запрос к api.mospolytech.ru с заголовком
// Authorization: Bearer <jwt>. При ответе 401 пытается один раз обновить JWT
// (RefreshToken) и повторить запрос.
//
// Тело запроса (req.Body) должно быть пригодно для повторной отправки или nil;
// для безопасного ретрая используйте req.GetBody (http.NewRequest задаёт его
// автоматически для bytes/strings.Reader).
func (c *Client) DoAPI(req *http.Request) (*http.Response, error) {
	c.mu.RLock()
	jwt := c.tokens.JWT
	c.mu.RUnlock()
	if jwt == "" {
		return nil, ErrNotAuthenticated
	}

	req.Header.Set("Authorization", "Bearer "+jwt)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusUnauthorized {
		return resp, nil
	}

	// 401 — пробуем обновить токен и повторить один раз.
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if err := c.RefreshToken(req.Context()); err != nil {
		return nil, err
	}

	retry := req.Clone(req.Context())
	if req.GetBody != nil {
		b, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		retry.Body = b
	}
	c.mu.RLock()
	retry.Header.Set("Authorization", "Bearer "+c.tokens.JWT)
	c.mu.RUnlock()

	return c.httpClient.Do(retry)
}
