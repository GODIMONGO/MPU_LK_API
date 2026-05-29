//go:build integration

// Интеграционные тесты против живого ЛК. Запуск:
//
//	MPU_LOGIN=<логин> MPU_PASSWORD=<пароль> go test -tags integration -v
//
// По умолчанию (без тега integration) не компилируются и не попадают в CI.
// Выполняются только НЕизменяющие (GET) запросы.
package mpulk_test

import (
	"context"
	"os"
	"testing"
	"time"

	mpulk "github.com/GODIMONGO/MPU_LK_API"
)

func liveClient(t *testing.T) (*mpulk.Client, context.Context) {
	t.Helper()
	login, password := os.Getenv("MPU_LOGIN"), os.Getenv("MPU_PASSWORD")
	if login == "" || password == "" {
		t.Skip("MPU_LOGIN/MPU_PASSWORD не заданы")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)

	c := mpulk.New()
	if _, err := c.Login(ctx, login, password); err != nil {
		t.Fatalf("login: %v", err)
	}
	return c, ctx
}

// TestLive_ReadEndpoints проверяет, что все типизированные read-методы успешно
// декодируют реальные ответы сервера (структуры совпадают с API).
func TestLive_ReadEndpoints(t *testing.T) {
	c, ctx := liveClient(t)

	type step struct {
		name string
		fn   func() error
	}
	steps := []step{
		{"GetUser", func() error { _, e := c.GetUser(ctx); return e }},
		{"GetSessionSchedule", func() error { _, e := c.GetSessionSchedule(ctx, nil); return e }},
		{"GetAcademicPerformance", func() error { _, e := c.GetAcademicPerformance(ctx, 1); return e }},
		{"GetPayments", func() error { _, e := c.GetPayments(ctx); return e }},
		{"GetNotifications", func() error { _, e := c.GetNotifications(ctx); return e }},
		{"GetVaccines", func() error { _, e := c.GetVaccines(ctx); return e }},
		{"GetPEPStatus", func() error { _, e := c.GetPEPStatus(ctx); return e }},
		{"GetTaxCerts", func() error { _, e := c.GetTaxCerts(ctx); return e }},
		{"GetBankCards", func() error { _, e := c.GetBankCards(ctx); return e }},
		{"GetUsedBank", func() error { _, e := c.GetUsedBank(ctx); return e }},
		{"GetArrearsGraph", func() error { _, e := c.GetArrearsGraph(ctx); return e }},
		{"GetFamilyContacts", func() error { _, e := c.GetFamilyContacts(ctx); return e }},
		{"GetDialogues", func() error { _, e := c.GetDialogues(ctx); return e }},
		{"GetGroupChat", func() error { _, e := c.GetGroupChat(ctx); return e }},
		{"GetAppRequests", func() error { _, e := c.GetAppRequests(ctx); return e }},
		{"GetAppData", func() error { _, e := c.GetAppData(ctx); return e }},
		{"GetAdminLinks", func() error { _, e := c.GetAdminLinks(ctx); return e }},
		{"GetDocList", func() error { _, e := c.GetDocList(ctx); return e }},
		{"GetAlerts", func() error { _, e := c.GetAlerts(ctx); return e }},
		{"GetProjectActivity", func() error { _, e := c.GetProjectActivity(ctx); return e }},
		{"GetGroups4ChangeGroup", func() error { _, e := c.GetGroups4ChangeGroup(ctx); return e }},
		{"GetMedicalCertificateRequest", func() error { _, e := c.GetMedicalCertificateRequest(ctx); return e }},
		{"GetHighComfortRequest", func() error { _, e := c.GetHighComfortRequest(ctx); return e }},
		{"GetDPORequest", func() error { _, e := c.GetDPORequest(ctx); return e }},
		{"GetGroups", func() error { _, e := c.GetGroups(ctx, "1", 1, 5); return e }},
		{"GetDivisions", func() error { _, e := c.GetDivisions(ctx, "", 1); return e }},
		{"GetStudents", func() error { _, e := c.GetStudents(ctx, "", "", 1, 3); return e }},
		{"GetMyRoles", func() error { _, e := c.GetMyRoles(ctx); return e }},
	}

	for _, s := range steps {
		s := s
		t.Run(s.name, func(t *testing.T) {
			if err := s.fn(); err != nil {
				t.Errorf("%s: %v", s.name, err)
			}
		})
	}
}
