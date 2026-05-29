package mpulk

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

// PerformanceRecord — запись об аттестации (экзамен/зачёт) из ведомости.
type PerformanceRecord struct {
	ID        FlexString `json:"id"`
	BillNum   FlexString `json:"bill_num"`
	BillType  FlexString `json:"bill_type"`
	DocType   FlexString `json:"doc_type"`
	Name      FlexString `json:"name"` // дисциплина
	ExamDate  FlexString `json:"exam_date"`
	ExamTime  FlexString `json:"exam_time"`
	ExamType  FlexString `json:"exam_type"`
	Grade     FlexString `json:"grade"`
	TicketNum FlexString `json:"ticket_num"`
	Teacher   FlexString `json:"teacher"`
	Chair     FlexString `json:"chair"`
	Course    FlexString `json:"course"`
	Year      FlexString `json:"year"`
	Semester  FlexString `json:"semestr"`
}

type performanceResponse struct {
	AcademicPerformance []PerformanceRecord `json:"academicPerformance"`
}

// GetAcademicPerformance возвращает академическую успеваемость за указанный
// семестр (lk_api.php?getAcademicPerformance&semestr=N).
func (c *Client) GetAcademicPerformance(ctx context.Context, semester int) ([]PerformanceRecord, error) {
	raw, err := c.LKGet(ctx, "getAcademicPerformance&semestr="+strconv.Itoa(semester))
	if err != nil {
		return nil, err
	}
	var pr performanceResponse
	if err := json.Unmarshal(raw, &pr); err != nil {
		return nil, fmt.Errorf("mpulk: parse academic performance: %w", err)
	}
	return pr.AcademicPerformance, nil
}
