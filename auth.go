package mpulk

import (
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// loginResponse — JSON-ответ lk_api.php на успешный логин.
type loginResponse struct {
	Token        string `json:"token"`
	GUID         string `json:"guid"`
	JWT          string `json:"jwt"`
	JWTRefresh   string `json:"jwt_refresh"`
	ADLogin      string `json:"AD_login"`
	ADPwdExpired bool   `json:"AD_pwd_expired"`
	ADDomain     string `json:"AD_domain"`
}

// Login авторизуется по логину (email) и паролю.
//
// При успехе токены сохраняются в клиенте и возвращаются в Tokens. Возможные
// ошибки: ErrInvalidCredentials (неверные данные), *PasswordExpiredError
// (истёк пароль AD), *APIError (неожиданный ответ).
func (c *Client) Login(ctx context.Context, login, password string) (Tokens, error) {
	form := url.Values{}
	form.Set("ulogin", login)
	form.Set("upassword", password)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.lkBaseURL+"/lk_api.php", strings.NewReader(form.Encode()))
	if err != nil {
		return Tokens{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Tokens{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	// Сервер отвечает 400 (пустое тело) на неверные учётные данные.
	if resp.StatusCode == http.StatusBadRequest {
		return Tokens{}, ErrInvalidCredentials
	}
	if resp.StatusCode != http.StatusOK {
		return Tokens{}, &APIError{Op: "login", StatusCode: resp.StatusCode, Body: string(body)}
	}

	var lr loginResponse
	if err := json.Unmarshal(body, &lr); err != nil {
		return Tokens{}, &APIError{Op: "login", StatusCode: resp.StatusCode, Body: string(body)}
	}

	// Истёкший пароль доменной учётной записи.
	if lr.ADPwdExpired && lr.Token == "" {
		domain := lr.ADDomain
		if domain == "" {
			domain = "staff"
		}
		return Tokens{}, &PasswordExpiredError{Login: login, ADDomain: domain}
	}
	if lr.Token == "" {
		return Tokens{}, &APIError{Op: "login", StatusCode: resp.StatusCode, Body: string(body)}
	}

	tokens := Tokens{Token: lr.Token, JWT: lr.JWT, JWTRefresh: lr.JWTRefresh, GUID: lr.GUID}

	// Best-effort: поднимаем старую PHP-сессию (cookies) — как делает фронтенд.
	// Ошибки игнорируются намеренно.
	c.establishPHPSession(ctx, login, password)

	c.mu.Lock()
	c.tokens = tokens
	c.mu.Unlock()

	return tokens, nil
}

// establishPHPSession повторяет вторичный запрос фронтенда: POST /old с
// multipart-формой auth_action=userlogin для получения cookie PHP-сессии.
func (c *Client) establishPHPSession(ctx context.Context, login, password string) {
	var buf strings.Builder
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("ulogin", login)
	_ = mw.WriteField("upassword", password)
	_ = mw.WriteField("auth_action", "userlogin")
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.lkBaseURL,
		strings.NewReader(buf.String()))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// Logout очищает локально сохранённые токены (серверная сессия не инвалидируется).
func (c *Client) Logout() {
	c.mu.Lock()
	c.tokens = Tokens{}
	c.mu.Unlock()
}
