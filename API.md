# API личного кабинета Московского Политеха — полный инвентарь

Документ восстановлен реверс-инжинирингом фронтенда ЛК (`e.mospolytech.ru`,
Vite-бандл `index-*.js` + 178 чанков) и частично подтверждён живыми запросами
к реальной учётной записи студента. Помечено:

- ✅ — форма запроса и/или ответа проверена на живом API;
- 🔎 — извлечено из фронтенда, форма ответа не проверялась;
- ⚠️ — **изменяет состояние аккаунта / отправляет сообщения / юридически
  значимо** (подпись договоров, смена пароля, заявления). Вызывать с
  осторожностью.

> Полный список GET-эндпоинтов, форма ответа которых подтверждена живыми
> интеграционными тестами, см. в разделе [«Соответствие методам
> библиотеки»](#соответствие-методам-библиотеки) — для них в библиотеке есть
> типизированные методы.

## Системы авторизации

ЛК использует две независимые системы токенов:

| Токен | Где берётся | Как передаётся | Кому |
|-------|-------------|----------------|------|
| `token` (legacy) | ответ логина | query `?...&token=<token>` (как есть, уже percent-encoded) + cookie `PHPSESSID` | `e.mospolytech.ru/old/lk_api.php` |
| `jwt` / `jwt_refresh` | ответ логина, `/auth/token/reissue` | заголовок `Authorization: Bearer <jwt>` | сервисы `api.mospolytech.ru/*` |

**Логин:** `POST https://e.mospolytech.ru/old/lk_api.php`
с телом `ulogin=<AD-login>&upassword=<пароль>` (form-urlencoded, `withCredentials`).
Ответ (✅):

```json
{
  "token": "...", "guid": "<uuid>",
  "jwt": "<JWT>", "jwt_refresh": "...",
  "AD_login": "...", "AD_domain": "stud|staff|...",
  "AD_pwd_expired": false
}
```

- Неверные данные → HTTP 400 с пустым телом.
- Истёкший пароль AD → `AD_pwd_expired:true` без `token`.

JWT (RS256) содержит claim `IndividualGuid`, роль (`role`), `iss`/`aud`
(`HumanResourcesDepartment`), `exp` (~30 минут).

Вторичный запрос фронтенда для PHP-сессии:
`POST /old` (multipart) с `auth_action=userlogin`.

---

## 1. Legacy API — `https://e.mospolytech.ru/old/lk_api.php`

Все вызовы — `?<action>&token=<token>` (GET) или с телом form-urlencoded (POST).

### Профиль и личные данные
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getUser` | ✅ профиль (см. тип `User`); проверка валидности токена |
| GET | `getContactData` | 🔎 контактные данные |
| POST | `saveContactData=1` | ⚠️🔎 сохранить контактные данные |
| GET | `getCheckData` | 🔎 данные для сверки |
| POST | `saveCheckData=1` | ⚠️🔎 сохранить сверку |
| GET | `getChildren` | 🔎 дети |
| POST | `saveChildren=1` | ⚠️🔎 сохранить детей |
| GET | `deleteChildren=<id>` | ⚠️🔎 удалить ребёнка |
| GET | `getFamilyContacts` | 🔎 контакты семьи |
| POST | `saveFamilyContacts=1` | ⚠️🔎 сохранить контакты семьи |
| GET | `PDinfo` | 🔎 сведения о персональных данных |
| POST | `changeEmail=1` | ⚠️🔎 смена email |
| POST | `changePhone=1` | ⚠️🔎 смена телефона |
| POST | `changeAvatar=1` | ⚠️🔎 смена аватара (multipart) |
| POST | `changeADPass=1` | ⚠️🔎 **смена пароля доменной учётки** |
| POST | `changeStaffAddress=1` | ⚠️🔎 адрес (сотрудники) |
| POST | `changeStaffPhone=1` | ⚠️🔎 телефон (сотрудники) |

### Расписание
| Метод | Action | Параметры |
|------|--------|-----------|
| GET | `getSchedule` | ✅ `group=<группа>` или `session=1`; опц. `mode`, `from`, `to` |
| GET | `getScheduleTeacher` | 🔎 `fio=<ФИО>`; опц. `session=1`, `mode/from/to` |

### Успеваемость и учебные заявления
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getAcademicPerformance` | ✅ `semestr=<N>` — ведомость |
| GET | `getDisciplineCreditApplication` | 🔎 заявление на перезачёт |
| POST | `postDisciplineCreditApplication` | ⚠️🔎 подать |
| GET | `withdrawDisciplineCreditApplication` | ⚠️🔎 отозвать |
| GET | `getIndividualPlanApplication` | 🔎 заявление на ИУП |
| POST | `postIndividualPlanApplication` | ⚠️🔎 подать |
| GET | `withdrawIndividualPlanApplication` | ⚠️🔎 отозвать |
| GET | `getGroups4ChangeGroup` | 🔎 группы для смены |
| GET | `checkGraduateGroup` | 🔎 проверка выпускной группы |
| POST | `postGraduatePoll` | ⚠️🔎 опрос выпускников |

### Финансы
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getPayments` | ✅ договоры и платежи (тип `Payments`) |
| GET | `getArrearsGraph` | 🔎 график задолженности |
| GET | `getBankCards` | 🔎 банковские карты |
| POST | `setBankCard` | ⚠️🔎 добавить карту |
| GET | `withdrawBankCard=<id>` | ⚠️🔎 удалить карту |
| GET | `getUsedBank` | 🔎 выбранный банк |
| POST | `setUsedBank` | ⚠️🔎 выбрать банк |

### Налоговые справки
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getTaxCert` | 🔎 справки 2-НДФЛ / о доходах |
| GET | `createTaxCert=<id>` | ⚠️🔎 сформировать справку |
| POST | `createTaxCertRequest` | ⚠️🔎 запрос справки |

### Уведомления и сообщения
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getNotifications` | ✅ уведомления (тип `Notification`) |
| GET | `getNotification` | 🔎 одно уведомление |
| GET | `getStaffNotifications` | 🔎 уведомления сотрудника |
| GET | `viewNotification=<id>` | 🔎 отметить просмотренным |
| GET | `getAlerts` | 🔎 алерты |
| GET | `clearAllNotifications` | ⚠️🔎 очистить все |
| GET | `clearNotificationById=<id>` | ⚠️🔎 очистить одно |
| GET | `getMsgDialogues` | 🔎 диалоги |
| GET | `getMessagesInDialogue=<id>` | 🔎 сообщения диалога |
| POST | `newMessage=1&<...>` | ⚠️🔎 **отправить сообщение** |
| GET | `getGroupChat` | 🔎 групповой чат |

### ЭДО / договоры (ПЭП)
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getPEPStatus` | ✅ статус простой электронной подписи |
| GET | `setPEPAccept` | ⚠️🔎 принять оферту ПЭП |
| GET | `setPEPAcceptClient` | ⚠️🔎 `client_guid`, `client_pass` |
| GET | `signAgreement=<id>` | ⚠️🔎 **подписать соглашение**; опц. `pass_student`, `pass_client` |
| GET | `signContract=<id>` | ⚠️🔎 **подписать договор** |
| POST | `mailCode4Agreement=1` | ⚠️🔎 выслать код для соглашения |
| POST | `mailCode4Client=1` | ⚠️🔎 выслать код клиенту |

### Заявления / приложения / документы
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getAppData` | 🔎 данные формы заявления |
| POST | `saveAppData=<formId>` | ⚠️🔎 сохранить заявление |
| GET | `getAppRequests` | 🔎 поданные заявки |
| GET | `getAdminLinks` | 🔎 админ-ссылки |
| GET | `getDocList` | 🔎 список документов |
| GET | `viewDoc=<id>` | 🔎 просмотр документа |

### Справочники / поиск
| Метод | Action | Параметры |
|------|--------|-----------|
| GET | `getDivs=<q>` | 🔎 `page=1` — подразделения |
| GET | `getGroups=<q>` | 🔎 `perpage=30&page=1` — группы |
| GET | `getStaff` | 🔎 `search,division,page,perpage` |
| GET | `getStudents` | 🔎 `search,group,page,perpage` |
| GET | `getADName` | 🔎 `fio`, `pn` |
| GET | `getPhoneBookData=<q>` | 🔎 телефонный справочник |
| POST | `setPhoneBookData=1` | ⚠️🔎 запись в справочник |

### ДПО (доп. образование)
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getDPOPrograms` | 🔎 программы ДПО |
| GET | `getDPORequest` | 🔎 заявка ДПО |
| POST | `postDPOrequest` | ⚠️🔎 подать заявку |
| GET | `withdrawDPOProgram` | ⚠️🔎 отозвать |

### Медицина / прививки
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getVaccines` | ✅ прививки (covid19, грипп), ОМС |
| POST | `setVaccineGripp` | ⚠️🔎 данные прививки от гриппа |
| POST | `setOMS` | ⚠️🔎 полис ОМС |
| GET | `getRequestMedicalCertificate` | 🔎 справка для физкультуры |

### Общежитие / комфорт
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getRequestHighComfort` | 🔎 заявка на повышенный комфорт |
| POST | `postRequestHighComfort=1` | ⚠️🔎 подать заявку |
| GET | `usg_gethostel_o` / `_ao` / `_z` / `_ooz` | 🔎 очереди на заселение (разные категории) |
| GET | `usg_gethostel_family` | 🔎 семейное общежитие |
| GET | `usg_gethostel_benefit` / `_benefit_payment` | 🔎 льготы по оплате |

### Кадровые (сотрудники)
| Метод | Action | Заметки |
|------|--------|---------|
| GET | `getVacations` | 🔎 отпуска |

---

## 2. Сервисы `https://api.mospolytech.ru/*` (Bearer JWT)

### `/auth`
| Метод | Путь | Заметки |
|------|------|---------|
| POST | `/auth/token/reissue` | ✅ `{refresh_token}` → `{access_token, refresh_token}` |
| GET | `/auth/health` | 🔎 healthcheck |

### `/lk/science` — публикации и научная деятельность
| Метод | Путь | Заметки |
|------|------|---------|
| GET | `/lk/science/article/application/` | 🔎 заявки на статьи |
| GET | `/lk/science/article/application/approver/` | 🔎 заявки на согласование |
| GET | `/lk/science/article/{id}` | 🔎 статья |
| GET | `/lk/science/article/{id}/details` | 🔎 детали статьи |
| POST | `/lk/science/article/all` | 🔎 список статей |
| POST | `/lk/science/article/application` | ⚠️🔎 создать заявку |
| POST | `/lk/science/article/application/all` | 🔎 список заявок |
| POST | `/lk/science/article/application/approver/all` | 🔎 список на согласование |
| POST | `/lk/science/article/application/{id}/approve` | ⚠️🔎 согласовать |
| POST | `/lk/science/article/application/{id}/decline` | ⚠️🔎 отклонить |
| POST | `/lk/science/data` | 🔎 данные |
| GET | `/lk/science/fraction-share/stats/author` | 🔎 статистика долевого участия (автор) |
| GET | `/lk/science/fraction-share/stats/department` | 🔎 по кафедре |
| GET | `/lk/science/fraction-share/stats/faculty` | 🔎 по факультету |

### `/lk/subdivision`, `/lk/role`
| Метод | Путь | Заметки |
|------|------|---------|
| GET | `/lk/subdivision/` | 🔎 подразделения |
| POST | `/lk/subdivision/all` | 🔎 список подразделений |
| GET | `/lk/role/me` | 🔎 роли текущего пользователя |

### `/physedjournal` — журнал физкультуры
| Метод | Путь | Заметки |
|------|------|---------|
| GET | `/physedjournal/student` | 🔎 список студентов |
| GET | `/physedjournal/student/{id}` | 🔎 студент |
| GET | `/physedjournal/teacher/{id}` | 🔎 преподаватель |
| GET | `/physedjournal/group` | 🔎 группы |
| GET | `/physedjournal/competition` | 🔎 соревнования |
| POST | `/physedjournal/points/standard` | ⚠️🔎 баллы за норматив |
| POST | `/physedjournal/points/visit` | ⚠️🔎 баллы за посещение |
| POST | `/physedjournal/points/other` | ⚠️🔎 прочие баллы |
| POST | `/physedjournal/student/archive` | ⚠️🔎 архивировать студента |
| POST | `/physedjournal/student/health-group` | ⚠️🔎 группа здоровья |
| POST | `/physedjournal/student/specialization` | ⚠️🔎 специализация |
| POST | `/physedjournal/competition` | ⚠️🔎 создать соревнование |
| DELETE | `/physedjournal/points/{standard,visit,other}/{id}` | ⚠️🔎 удалить баллы |
| DELETE | `/physedjournal/competition` | ⚠️🔎 удалить соревнование |

### `/lkcachingservice/PhoneBook`
| Метод | Путь | Заметки |
|------|------|---------|
| GET | `/lkcachingservice/PhoneBook/GetCachedData` | 🔎 телефонный справочник (кэш) |

### `/tutorial/api` — обучающие туры
| Метод | Путь | Заметки |
|------|------|---------|
| GET | `/tutorial/api/users/tutorials` | 🔎 пройденные туры |
| POST | `/tutorial/api/tutorials/init` | 🔎 инициализация |
| POST | `/tutorial/api/users/{call,enableTutorial,rerun,reset,sync,tutorials}` | 🔎 управление турами |
| DELETE | `/tutorial/api/users/clear` | 🔎 сброс |

### `/ticketsservice` — техподдержка (helpdesk)
| Метод | Путь | Заметки |
|------|------|---------|
| POST | `/ticketsservice/tickets` | ⚠️🔎 создать заявку |
| GET | `/ticketsservice/handbooks/locations` | 🔎 справочник локаций |
| GET | `/ticketsservice/handbooks/service-areas` | 🔎 области обслуживания |
| GET | `/ticketsservice/handbooks/it-services/{id}` | 🔎 ИТ-сервисы |
| GET | `/ticketsservice/handbooks/{id}` | 🔎 произвольный справочник |

### Прочие хосты/сервисы (определены во фронтенде)
| Хост / база | Назначение |
|-------------|-----------|
| `https://api.mospolytech.ru/config/` | 🔎 серверная конфигурация ЛК (GET/POST) |
| `https://api.mospolytech.ru/serviceforfrontpersonnelorders` | 🔎 кадровые приказы (инстанс определён; вызовы под студенческой ролью не выполняются) |
| `https://dir.mospolytech.ru/Client/` | 🔎 directory-сервис |

---

## Соответствие методам библиотеки

Все перечисленные методы проверены на живом API интеграционными тестами
(`go test -tags integration`).

| API | Метод `mpulk` |
|-----|---------------|
| login | `Client.Login` |
| token/reissue | `Client.RefreshToken` |
| getUser | `Client.GetUser` |
| getSchedule (group) | `Client.GetGroupSchedule` |
| getSchedule (session) | `Client.GetSessionSchedule` |
| getScheduleTeacher | `Client.GetTeacherSchedule` |
| getAcademicPerformance | `Client.GetAcademicPerformance` |
| PDinfo | `Client.GetProjectActivity` |
| getAppData | `Client.GetAppData` |
| getGroups4ChangeGroup | `Client.GetGroups4ChangeGroup` |
| getPayments | `Client.GetPayments` |
| getTaxCert | `Client.GetTaxCerts` |
| getBankCards | `Client.GetBankCards` |
| getUsedBank | `Client.GetUsedBank` |
| getArrearsGraph | `Client.GetArrearsGraph` |
| getNotifications | `Client.GetNotifications` |
| getAlerts | `Client.GetAlerts` |
| getDocList | `Client.GetDocList` |
| getMsgDialogues | `Client.GetDialogues` |
| getGroupChat | `Client.GetGroupChat` |
| getAppRequests | `Client.GetAppRequests` |
| getAdminLinks | `Client.GetAdminLinks` |
| getDPORequest | `Client.GetDPORequest` |
| getRequestMedicalCertificate | `Client.GetMedicalCertificateRequest` |
| getRequestHighComfort | `Client.GetHighComfortRequest` |
| getPEPStatus | `Client.GetPEPStatus` |
| getVaccines | `Client.GetVaccines` |
| getFamilyContacts | `Client.GetFamilyContacts` |
| getContactData / getChildren | `Client.GetContactData` / `Client.GetChildren` (raw) |
| getGroups / getDivs / getStudents | `Client.GetGroups` / `GetDivisions` / `GetStudents` (`Page[T]`) |
| `/lk/role/me` | `Client.GetMyRoles` |
| любое `lk_api.php?...` (GET) | `Client.LKGet` |
| любое `lk_api.php?...` (POST) | `Client.LKPostForm` |
| любой сервис `api.mospolytech.ru/*` | `Client.APIGetJSON` / `Client.APIPostJSON` / `Client.DoAPI` |
