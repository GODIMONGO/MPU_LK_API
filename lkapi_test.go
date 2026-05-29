package mpulk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newLKTestClient поднимает фейковый lk_api.php, отдающий body на любой запрос,
// и возвращает клиент с валидным legacy-токеном.
func newLKTestClient(t *testing.T, wantQuery string, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "T1" {
			http.Error(w, "bad token", http.StatusForbidden)
			return
		}
		if wantQuery != "" && r.URL.RawQuery == "" {
			t.Errorf("empty query, want contains %q", wantQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := New(WithLKBaseURL(srv.URL))
	c.SetTokens(Tokens{Token: "T1"})
	return c
}

func TestLKGet_NotAuthenticated(t *testing.T) {
	c := New()
	if _, err := c.LKGet(context.Background(), "getUser"); err != ErrNotAuthenticated {
		t.Fatalf("want ErrNotAuthenticated, got %v", err)
	}
}

func TestGetPayments(t *testing.T) {
	body := `{"contracts":{"education":[{"id":"7","number":"Д-1","sum":"100","balance":"-50","payments":[{"date":"2026-01-01","value":"50"}],"agreements":[{"id":"1","status":"signed"}]}],"dormitory":[]}}`
	c := newLKTestClient(t, "getPayments", body)
	p, err := c.GetPayments(context.Background())
	if err != nil {
		t.Fatalf("GetPayments: %v", err)
	}
	if len(p.Education) != 1 || p.Education[0].ID != "7" {
		t.Fatalf("unexpected education: %+v", p.Education)
	}
	if len(p.Education[0].Payments) != 1 || p.Education[0].Payments[0].Value != "50" {
		t.Fatalf("unexpected payments: %+v", p.Education[0].Payments)
	}
	if len(p.Education[0].Agreements) != 1 || p.Education[0].Agreements[0].Status != "signed" {
		t.Fatalf("unexpected agreements: %+v", p.Education[0].Agreements)
	}
}

func TestGetSchedule(t *testing.T) {
	body := `{"2026-06-08":{"lessons":[{"name":"Матан","timeInterval":"9:00-10:30","place":"ауд.1","teachers":["Иванов"],"teachersFull":[{"id":5,"name":"Иванов"}]}]}}`
	c := newLKTestClient(t, "getSchedule&session=1", body)
	s, err := c.GetSessionSchedule(context.Background(), nil)
	if err != nil {
		t.Fatalf("GetSessionSchedule: %v", err)
	}
	day, ok := s["2026-06-08"]
	if !ok || len(day.Lessons) != 1 {
		t.Fatalf("unexpected schedule: %+v", s)
	}
	if day.Lessons[0].Name != "Матан" || day.Lessons[0].TeachersFull[0].ID != 5 {
		t.Fatalf("unexpected lesson: %+v", day.Lessons[0])
	}
}

func TestGetAcademicPerformance(t *testing.T) {
	body := `{"academicPerformance":[{"id":"1","name":"Физика","grade":"5","semestr":"1"}]}`
	c := newLKTestClient(t, "getAcademicPerformance&semestr=1", body)
	recs, err := c.GetAcademicPerformance(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetAcademicPerformance: %v", err)
	}
	if len(recs) != 1 || recs[0].Name != "Физика" || recs[0].Grade != "5" {
		t.Fatalf("unexpected records: %+v", recs)
	}
}

func TestGetNotifications(t *testing.T) {
	body := `[{"id":"1","type":"info","title":"Т","text":"текст"}]`
	c := newLKTestClient(t, "getNotifications", body)
	ns, err := c.GetNotifications(context.Background())
	if err != nil {
		t.Fatalf("GetNotifications: %v", err)
	}
	if len(ns) != 1 || ns[0].Title != "Т" {
		t.Fatalf("unexpected notifications: %+v", ns)
	}
}

func TestAPIGetJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer J1" {
			http.Error(w, "no bearer", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != ServicePhysEd+"/student" {
			http.Error(w, "bad path", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(WithAPIBaseURL(srv.URL))
	c.SetTokens(Tokens{JWT: "J1"})

	var out struct {
		OK bool `json:"ok"`
	}
	if err := c.APIGetJSON(context.Background(), ServicePhysEd, "/student", &out); err != nil {
		t.Fatalf("APIGetJSON: %v", err)
	}
	if !out.OK {
		t.Fatalf("unexpected out: %+v", out)
	}
}
