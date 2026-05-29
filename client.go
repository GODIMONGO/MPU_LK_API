// Package mpulk реализует авторизацию в личном кабинете Московского Политеха
// (e.mospolytech.ru) и работу с его API.
//
// Поток авторизации восстановлен из фронтенда ЛК и состоит из двух независимых
// систем токенов:
//
//   - legacy-токен (поле "token") — передаётся query-параметром в lk_api.php
//     (старое PHP-API на https://e.mospolytech.ru/old);
//   - JWT (access/refresh) — передаётся заголовком Authorization: Bearer
//     для сервисов на https://api.mospolytech.ru.
//
// Базовый сценарий:
//
//	c := mpulk.New()
//	sess, err := c.Login(ctx, "user@example.com", "secret")
//	if err != nil { ... }
//	user, err := c.GetUser(ctx)
package mpulk

import (
	"net/http"
	"net/http/cookiejar"
	"sync"
	"time"
)

// Базовые URL по умолчанию.
const (
	// DefaultLKBaseURL — старое PHP-API (lk_api.php, логин, PHP-сессия).
	DefaultLKBaseURL = "https://e.mospolytech.ru/old"
	// DefaultAPIBaseURL — новые сервисы (JWT, token/reissue).
	DefaultAPIBaseURL = "https://api.mospolytech.ru"
)

// Базовые пути сервисов на api.mospolytech.ru (относительно DefaultAPIBaseURL).
// Используются методами DoAPI/доступными хелперами для обращения к конкретным
// микросервисам ЛК. Подробный перечень эндпоинтов — в API.md.
const (
	// ServiceAuth — выдача и обновление JWT.
	ServiceAuth = "/auth"
	// ServiceLK — научная деятельность, подразделения, роли (/lk/science, /lk/subdivision, /lk/role).
	ServiceLK = "/lk"
	// ServicePhoneBook — кэширующий сервис телефонного справочника.
	ServicePhoneBook = "/lkcachingservice/PhoneBook"
	// ServicePhysEd — журнал физической культуры.
	ServicePhysEd = "/physedjournal"
	// ServicePersonnelOrders — кадровые приказы (отпуска и т. п.).
	ServicePersonnelOrders = "/serviceforfrontpersonnelorders"
	// ServiceTutorial — обучающие туры по интерфейсу ЛК.
	ServiceTutorial = "/tutorial/api"
	// ServiceConfig — серверная конфигурация ЛК.
	ServiceConfig = "/config"
	// ServiceTickets — заявки в техподдержку (helpdesk) и справочники.
	ServiceTickets = "/ticketsservice"
)

// Tokens хранит выданные при авторизации токены обеих систем.
type Tokens struct {
	// Token — legacy-токен для lk_api.php.
	Token string
	// JWT — access-токен (Authorization: Bearer) для api.mospolytech.ru.
	JWT string
	// JWTRefresh — refresh-токен для обновления JWT через token/reissue.
	JWTRefresh string
	// GUID — идентификатор пользователя (IndividualGuid из JWT), приходит в
	// ответе логина. Может пригодиться для адресных запросов к сервисам.
	GUID string
}

// Client — потокобезопасный клиент ЛК. Создавайте через New.
type Client struct {
	httpClient *http.Client
	lkBaseURL  string
	apiBaseURL string

	mu     sync.RWMutex
	tokens Tokens
}

// Option настраивает Client.
type Option func(*Client)

// WithHTTPClient задаёт собственный *http.Client.
//
// Внимание: клиенту нужен непустой cookie jar — старое API логинит PHP-сессию
// через cookies (аналог withCredentials во фронтенде). Если у переданного
// клиента Jar == nil, New установит новый cookiejar автоматически.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithLKBaseURL переопределяет базовый URL старого API (без завершающего слеша).
func WithLKBaseURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.lkBaseURL = u
		}
	}
}

// WithAPIBaseURL переопределяет базовый URL новых сервисов (без завершающего слеша).
func WithAPIBaseURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.apiBaseURL = u
		}
	}
}

// New создаёт клиент с настройками по умолчанию, применяя переданные опции.
//
// По умолчанию используется http.Client с таймаутом 30s, cookie jar и
// системным набором корневых сертификатов. TLS-проверка НЕ отключается —
// при проблемах с цепочкой сертификатов подложите промежуточный CA через
// собственный *http.Client (WithHTTPClient).
func New(opts ...Option) *Client {
	jar, _ := cookiejar.New(nil)
	c := &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
		},
		lkBaseURL:  DefaultLKBaseURL,
		apiBaseURL: DefaultAPIBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	// Гарантируем наличие cookie jar даже при кастомном клиенте.
	if c.httpClient.Jar == nil {
		c.httpClient.Jar = jar
	}
	return c
}

// Tokens возвращает копию текущих токенов.
func (c *Client) Tokens() Tokens {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.tokens
}

// SetTokens заменяет хранимые токены (например, для восстановления сессии).
func (c *Client) SetTokens(t Tokens) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tokens = t
}

// IsAuthenticated сообщает, есть ли хотя бы legacy-токен.
func (c *Client) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.tokens.Token != ""
}
