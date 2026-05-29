# Changelog

Все значимые изменения проекта документируются в этом файле.
Формат основан на [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/),
проект придерживается [семантического версионирования](https://semver.org/lang/ru/).

## [Unreleased]

### Добавлено
- Авторизация: `Login` (две системы токенов: legacy + JWT), `RefreshToken`,
  управление сессией (`Tokens`/`SetTokens`/`IsAuthenticated`/`Logout`).
  В `Tokens` добавлено поле `GUID`.
- Типизированные методы для проверенных на живом API эндпоинтов:
  `GetUser`, `GetGroupSchedule`/`GetSessionSchedule`/`GetTeacherSchedule`,
  `GetAcademicPerformance`, `GetPayments`, `GetNotifications`, `GetVaccines`,
  `GetPEPStatus`, `GetTaxCerts`, `GetBankCards`, `GetUsedBank`,
  `GetArrearsGraph`, `GetFamilyContacts`, `GetDialogues`, `GetGroupChat`,
  `GetAppRequests`, `GetAppData`, `GetAdminLinks`, `GetDocList`, `GetAlerts`,
  `GetProjectActivity`, `GetGroups4ChangeGroup`, `GetMedicalCertificateRequest`,
  `GetHighComfortRequest`, `GetDPORequest`, `GetGroups`, `GetDivisions`,
  `GetStudents`, `GetMyRoles`.
- Универсальный доступ ко всему API: `LKGet`/`LKPostForm` (любые действия
  legacy `lk_api.php`), `APIGetJSON`/`APIPostJSON` и `DoAPI` (сервисы
  `api.mospolytech.ru`) + константы `Service*`.
- Тип `FlexString` — устойчивость к причудам PHP-API (поле может прийти строкой,
  `false`, числом или null).
- Постраничный generic-тип `Page[T]`.
- Полный инвентарь API в [API.md](API.md).
- Интеграционные тесты за build-тегом `integration`.
- Инфраструктура: лицензия MIT, `.gitignore`, GitHub Actions CI.

### Безопасность
- Пароли и токены не логируются.
- TLS-проверка включена по умолчанию.
- Мутирующие/юридически значимые эндпоинты (подпись договоров, смена пароля,
  отправка сообщений) не обёрнуты типизированно намеренно — доступны только
  через явные `LKPostForm`/`APIPostJSON` с предупреждениями в [API.md](API.md).
