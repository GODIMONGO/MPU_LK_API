package mpulk

import (
	"context"
	"encoding/json"
)

// User — данные пользователя из lk_api.php?getUser. Набор полей подтверждён на
// реальном ответе (учётная запись студента); часть полей может быть null или
// отсутствовать для иных категорий пользователей. Полный сырой объект доступен
// в Raw.
type User struct {
	ID           int        `json:"id"`
	Name         FlexString `json:"name"`
	Surname      FlexString `json:"surname"`
	Patronymic   FlexString `json:"patronymic"`
	Status       FlexString `json:"status"`      // напр. "Учится"
	UserStatus   FlexString `json:"user_status"` // напр. "stud"
	Course       FlexString `json:"course"`
	Avatar       FlexString `json:"avatar"`
	IsTokenValid bool       `json:"is_token_valid"`

	// Учебные данные.
	Faculty         FlexString `json:"faculty"`
	Group           FlexString `json:"group"`
	Specialty       FlexString `json:"specialty"`
	Specialization  FlexString `json:"specialization"`
	Code            FlexString `json:"code"`
	EducationForm   FlexString `json:"educationForm"`
	Finance         FlexString `json:"finance"`
	DegreeLevel     FlexString `json:"degreeLevel"`
	DegreeLength    FlexString `json:"degreeLength"`
	DegreeLengthStd FlexString `json:"degreeLength_standart"`
	EnterYear       FlexString `json:"enterYear"`

	// Личные данные.
	Birthday FlexString `json:"birthday"`
	Sex      FlexString `json:"sex"`
	Email    FlexString `json:"email"`
	Phone    FlexString `json:"phone"`

	// Прочее.
	Orders         []string `json:"orders"`
	HasAlerts      bool     `json:"hasAlerts"`
	LastAccess     FlexString `json:"lastaccess"`
	PassExpired    bool     `json:"pass_expired"`
	PassExpireDate *string  `json:"pass_expire_date"`
	VacationStart  *string  `json:"vacation_start"`
	VacationEnd    *string  `json:"vacation_end"`

	// Raw содержит полный объект user для доступа к прочим полям.
	Raw map[string]json.RawMessage `json:"-"`
}

type getUserResponse struct {
	User json.RawMessage `json:"user"`
}

// GetUser возвращает профиль текущего пользователя. Помимо данных, служит
// проверкой валидности legacy-токена (см. User.IsTokenValid).
//
// Требует предварительного Login (иначе ErrNotAuthenticated).
func (c *Client) GetUser(ctx context.Context) (*User, error) {
	raw, err := c.LKGet(ctx, "getUser")
	if err != nil {
		return nil, err
	}

	var gr getUserResponse
	if err := json.Unmarshal(raw, &gr); err != nil || len(gr.User) == 0 {
		return nil, &APIError{Op: "getUser", StatusCode: 200, Body: string(raw)}
	}

	var user User
	if err := json.Unmarshal(gr.User, &user); err != nil {
		return nil, &APIError{Op: "getUser", StatusCode: 200, Body: string(raw)}
	}
	_ = json.Unmarshal(gr.User, &user.Raw)

	return &user, nil
}
