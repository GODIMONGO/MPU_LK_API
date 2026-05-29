# mpulk

Go-библиотека для авторизации в личном кабинете Московского Политеха
(`e.mospolytech.ru`) и работы с его API.

## Установка

```sh
go get github.com/GODIMONGO/MPU_LK_API
```

```go
import mpulk "github.com/GODIMONGO/MPU_LK_API"
```

## Как это устроено

ЛК использует **две независимые системы токенов** (восстановлено из фронтенда):

| Токен | Назначение | Где применяется |
|-------|-----------|-----------------|
| `Token` (legacy) | старое PHP-API | query-параметр `?...&token=` к `lk_api.php` |
| `JWT` + `JWTRefresh` | новые сервисы | заголовок `Authorization: Bearer` к `api.mospolytech.ru` |

Поток логина:

1. `POST https://e.mospolytech.ru/old/lk_api.php` с телом
   `ulogin=<email>&upassword=<пароль>` (form-urlencoded, с cookies) →
   JSON `{ token, jwt, jwt_refresh }`.
2. Best-effort `POST /old` с `auth_action=userlogin` — поднимает PHP-сессию (cookies).
3. Обновление JWT: `POST https://api.mospolytech.ru/auth/token/reissue`
   с `{ refresh_token }` → `{ access_token, refresh_token }`.

## Использование

```go
c := mpulk.New()

tokens, err := c.Login(ctx, "user@example.com", "secret")
switch {
case errors.Is(err, mpulk.ErrInvalidCredentials):
    // неверный логин или пароль
case err != nil:
    var pwExp *mpulk.PasswordExpiredError
    if errors.As(err, &pwExp) {
        // истёк пароль AD: pwExp.ADDomain
    }
}

// Профиль пользователя (заодно проверяет валидность legacy-токена).
user, err := c.GetUser(ctx)
fmt.Println(user.Surname, user.Name, user.Group, user.IsTokenValid)

// Расписание, успеваемость, платежи, уведомления.
schedule, err := c.GetSessionSchedule(ctx, nil)
recs, err := c.GetAcademicPerformance(ctx, 1)   // ведомость за 1-й семестр
pay, err := c.GetPayments(ctx)
notes, err := c.GetNotifications(ctx)

// Любое legacy-действие без типизированной обёртки (token подставляется сам).
raw, err := c.LKGet(ctx, "getVaccines")

// Обновить JWT.
err = c.RefreshToken(ctx)

// Любой сервис api.mospolytech.ru с авто-refresh при 401.
var roles any
err = c.APIGetJSON(ctx, mpulk.ServiceLK, "/role/me", &roles)

// Полный контроль — произвольный запрос (Bearer + авто-refresh).
req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
    "https://api.mospolytech.ru/lk/...", nil)
resp, err := c.DoAPI(req)
```

> Полный перечень всех обнаруженных эндпоинтов (legacy `lk_api.php` и сервисы
> `api.mospolytech.ru/*`), с параметрами и пометками о проверенных/изменяющих
> вызовах — в **[API.md](API.md)**.

## API

**Авторизация и сессия**
- `New(opts ...Option) *Client` — опции: `WithHTTPClient`, `WithLKBaseURL`, `WithAPIBaseURL`.
- `(*Client).Login(ctx, login, password) (Tokens, error)` — `Tokens` несёт `Token/JWT/JWTRefresh/GUID`.
- `(*Client).RefreshToken(ctx) error`
- `Tokens() / SetTokens() / IsAuthenticated() / Logout()` — управление сессией.

**Типизированные данные (все методы проверены на живом API)**

Профиль и учёба:
- `GetUser` — профиль (неизвестные поля в `User.Raw`); `GetAppData` — данные для заявлений.
- `GetGroupSchedule` / `GetSessionSchedule` / `GetTeacherSchedule` — расписание.
- `GetAcademicPerformance(semester)` — ведомость; `GetProjectActivity` — проектная деятельность (рейтинг).
- `GetGroups4ChangeGroup` — группы для смены.

Финансы:
- `GetPayments` — договоры и платежи; `GetTaxCerts` — налоговые справки.
- `GetBankCards` / `GetUsedBank` — карты и банк выплат; `GetArrearsGraph` — задолженности.

Уведомления и сообщения:
- `GetNotifications`, `GetAlerts`, `GetDocList` — уведомления, объявления, документы.
- `GetDialogues` / `GetGroupChat` — личные сообщения и групповой чат.

Заявки и статусы:
- `GetAppRequests`, `GetAdminLinks`, `GetDPORequest`.
- `GetMedicalCertificateRequest`, `GetHighComfortRequest`, `GetPEPStatus`, `GetVaccines`.

Контакты и справочники:
- `GetFamilyContacts`, `GetContactData`, `GetChildren`.
- `GetGroups` / `GetDivisions` / `GetStudents` — поиск с пагинацией (`Page[T]`).

Сервисы `api.mospolytech.ru` (JWT):
- `GetMyRoles` — роли пользователя (`/lk/role/me`).

**Универсальный доступ ко всему API**
- `(*Client).LKGet(ctx, query) (json.RawMessage, error)` — любое GET-действие `lk_api.php`.
- `(*Client).LKPostForm(ctx, query, form) (json.RawMessage, error)` — любое POST-действие.
- `(*Client).APIGetJSON(ctx, service, path, out) error` / `APIPostJSON(...)` — сервисы `api.mospolytech.ru` (константы `Service*`).
- `(*Client).DoAPI(req) (*http.Response, error)` — произвольный запрос, Bearer + авто-refresh при 401.

Ошибки: `ErrInvalidCredentials`, `ErrNotAuthenticated`, `ErrNoRefreshToken`,
`*PasswordExpiredError`, `*APIError` (несёт сырое тело ответа для отладки).

## Замечания

- Клиент потокобезопасен; токены хранятся внутри `Client`.
- Нужен cookie jar (для PHP-сессии) — `New` создаёт его автоматически; при
  своём `*http.Client` без `Jar` он будет добавлен.
- TLS-проверка по умолчанию **включена** и проходит с системными корнями.
  Если столкнётесь с неполной цепочкой сертификата — подложите промежуточный
  CA через собственный `*http.Client` (`WithHTTPClient`), а не отключайте проверку.
- Пароли и токены библиотека не логирует.

## Тесты

```sh
go test ./...
```
