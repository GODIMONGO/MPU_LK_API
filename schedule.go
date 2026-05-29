package mpulk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// Lesson — занятие в расписании.
type Lesson struct {
	Name         FlexString     `json:"name"`
	TimeInterval FlexString     `json:"timeInterval"`
	Place        FlexString     `json:"place"`
	Rooms        []string       `json:"rooms"`
	Teachers     []string       `json:"teachers"`
	DateInterval FlexString     `json:"dateInterval"`
	Link         FlexString     `json:"link"`
	TeachersFull []TeacherBrief `json:"teachersFull"`
}

// TeacherBrief — краткие данные преподавателя в занятии.
type TeacherBrief struct {
	ID   int        `json:"id"`
	Name FlexString `json:"name"`
}

// ScheduleDay — занятия одного дня.
type ScheduleDay struct {
	Lessons []Lesson `json:"lessons"`
}

// Schedule — расписание: ключ — дата в формате "YYYY-MM-DD".
type Schedule map[string]ScheduleDay

// ScheduleRange ограничивает выборку расписания диапазоном дат. Все поля
// необязательны; формат дат — "YYYY-MM-DD". Mode соответствует параметру mode
// фронтенда (например, диапазонный режим).
type ScheduleRange struct {
	Mode string
	From string
	To   string
}

func (r *ScheduleRange) appendTo(v url.Values) {
	if r == nil {
		return
	}
	if r.Mode != "" {
		v.Set("mode", r.Mode)
	}
	if r.From != "" {
		v.Set("from", r.From)
	}
	if r.To != "" {
		v.Set("to", r.To)
	}
}

// GetGroupSchedule возвращает расписание учебной группы. r может быть nil
// (тогда отдаётся расписание по умолчанию — ближайший период).
func (c *Client) GetGroupSchedule(ctx context.Context, group string, r *ScheduleRange) (Schedule, error) {
	v := url.Values{}
	r.appendTo(v)
	q := "getSchedule&group=" + url.QueryEscape(group)
	if e := v.Encode(); e != "" {
		q += "&" + e
	}
	return c.scheduleRequest(ctx, q)
}

// GetSessionSchedule возвращает расписание сессии текущего пользователя
// (getSchedule&session=1).
func (c *Client) GetSessionSchedule(ctx context.Context, r *ScheduleRange) (Schedule, error) {
	v := url.Values{}
	r.appendTo(v)
	q := "getSchedule&session=1"
	if e := v.Encode(); e != "" {
		q += "&" + e
	}
	return c.scheduleRequest(ctx, q)
}

// GetTeacherSchedule возвращает расписание преподавателя по ФИО.
// Если session == true, отдаётся расписание сессии преподавателя.
func (c *Client) GetTeacherSchedule(ctx context.Context, fio string, session bool, r *ScheduleRange) (Schedule, error) {
	v := url.Values{}
	r.appendTo(v)
	q := "getScheduleTeacher&fio=" + url.QueryEscape(fio)
	if session {
		q += "&session=1"
	}
	if e := v.Encode(); e != "" {
		q += "&" + e
	}
	return c.scheduleRequest(ctx, q)
}

func (c *Client) scheduleRequest(ctx context.Context, query string) (Schedule, error) {
	raw, err := c.LKGet(ctx, query)
	if err != nil {
		return nil, err
	}
	var s Schedule
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("mpulk: parse schedule: %w", err)
	}
	return s, nil
}
