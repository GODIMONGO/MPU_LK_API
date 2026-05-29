package mpulk

import (
	"errors"
	"fmt"
)

// ErrInvalidCredentials возвращается, когда сервер отверг логин/пароль.
//
// Сервер lk_api.php отвечает на неверные учётные данные кодом 400 с пустым
// телом, поэтому этот случай маппится именно так.
var ErrInvalidCredentials = errors.New("mpulk: invalid credentials")

// ErrNotAuthenticated возвращается, когда метод требует токен, а его нет.
var ErrNotAuthenticated = errors.New("mpulk: not authenticated, call Login first")

// ErrNoRefreshToken возвращается из RefreshToken при отсутствии refresh-токена.
var ErrNoRefreshToken = errors.New("mpulk: no refresh token available")

// PasswordExpiredError означает, что пароль доменной учётной записи (AD) истёк
// и его необходимо сменить. Соответствует ответу AD_pwd_expired===true без token.
type PasswordExpiredError struct {
	Login    string
	ADDomain string
}

func (e *PasswordExpiredError) Error() string {
	return fmt.Sprintf("mpulk: AD password expired for %q (domain %q)", e.Login, e.ADDomain)
}

// APIError — неожиданный HTTP-ответ. Несёт сырое тело для отладки.
type APIError struct {
	Op         string // операция, например "login", "getUser"
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	body := e.Body
	if len(body) > 500 {
		body = body[:500] + "…"
	}
	return fmt.Sprintf("mpulk: %s: unexpected status %d: %s", e.Op, e.StatusCode, body)
}
