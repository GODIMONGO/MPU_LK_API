package mpulk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// mockLK поднимает фейковый lk_api.php, который по имени действия (первый
// query-параметр) отдаёт заранее заданный JSON.
func mockLK(t *testing.T, byAction map[string]string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "T1" {
			http.Error(w, "bad token", http.StatusForbidden)
			return
		}
		action := strings.SplitN(r.URL.RawQuery, "&", 2)[0]
		action = strings.SplitN(action, "=", 2)[0]
		body, ok := byAction[action]
		if !ok {
			http.Error(w, "no stub for "+action, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := New(WithLKBaseURL(srv.URL))
	c.SetTokens(Tokens{Token: "T1"})
	return c
}

func TestWrappers_Decode(t *testing.T) {
	ctx := context.Background()
	c := mockLK(t, map[string]string{
		"getVaccines":                  `[{"oms":"123","covid19":{"vac1_date":"2021-01-01"},"gripp":{"otkaz":true}}]`,
		"getPEPStatus":                 `[{"status":true,"fio":"Тест","clients":[]}]`,
		"getTaxCert":                   `[{"id":"1","year":"2025","summ":"100","payments":[{"summ":"50"}],"contracts":[{"contractNumber":"Д-1"}]}]`,
		"getBankCards":                 `{"pep_accepted":true,"can_select":false,"comment":"","cards":[]}`,
		"getUsedBank":                  `[{"file":"f","additionalBank":"Банк","createdAt":"2025"}]`,
		"getArrearsGraph":              `[{"name":"ИЦТМ","file":"f","subdivs":[]}]`,
		"getFamilyContacts":            `{"email":"e","m_fio":"Мать"}`,
		"getMsgDialogues":              `[{"id":"1","subject":"тема","opponent":{"name":"Х"},"lastmessage":{"text":"привет","readed":true}}]`,
		"getGroupChat":                 `{"link":"https://chat"}`,
		"getAppRequests":               `[{"id":"1","num":"7","subject":"s","files_output":[{"url":"u","fname":"f"}]}]`,
		"getAdminLinks":                `{"agreements":[],"DPO":[]}`,
		"getAppData":                   `{"guid_person":"g","PEP_status":true,"orders":[{"number":"1"}],"divisions_all":[{"id":"1","name":"n"}]}`,
		"getDocList":                   `[{"id":"1","name":"Док","viewed":false}]`,
		"getAlerts":                    `[{"id":"1","title":"T","content":"c"}]`,
		"PDinfo":                       `{"year":"2025","semestr":"1","raiting":"10"}`,
		"getGroups4ChangeGroup":        `["221-321","221-322"]`,
		"getRequestMedicalCertificate": `{"already_sent":false,"is_avaliable":true}`,
		"getRequestHighComfort":        `{"fio":"Х","already_sent":false,"is_avaliable":true}`,
		"getDPORequest":                `{"can_select":true,"prog_name":"П"}`,
		"getGroups":                    `{"pages":"1","per_page":"30","current_page":"1","items":["221-321"]}`,
		"getDivs":                      `{"pages":"1","per_page":"30","current_page":"1","items":["ИЦТМ"]}`,
		"getStudents":                  `{"pages":"1","per_page":"3","current_page":"1","items":[{"id":"5","fio":"Иванов","group":"221"}]}`,
	})

	if v, err := c.GetVaccines(ctx); err != nil || len(v) != 1 || !v[0].Gripp.Otkaz {
		t.Fatalf("GetVaccines: %v %+v", err, v)
	}
	if p, err := c.GetPEPStatus(ctx); err != nil || !p[0].Status {
		t.Fatalf("GetPEPStatus: %v %+v", err, p)
	}
	if tc, err := c.GetTaxCerts(ctx); err != nil || tc[0].Payments[0].Summ != "50" {
		t.Fatalf("GetTaxCerts: %v %+v", err, tc)
	}
	if b, err := c.GetBankCards(ctx); err != nil || !b.PEPAccepted {
		t.Fatalf("GetBankCards: %v %+v", err, b)
	}
	if u, err := c.GetUsedBank(ctx); err != nil || u[0].AdditionalBank != "Банк" {
		t.Fatalf("GetUsedBank: %v", err)
	}
	if a, err := c.GetArrearsGraph(ctx); err != nil || a[0].Name != "ИЦТМ" {
		t.Fatalf("GetArrearsGraph: %v", err)
	}
	if f, err := c.GetFamilyContacts(ctx); err != nil || f.MFIO != "Мать" {
		t.Fatalf("GetFamilyContacts: %v", err)
	}
	if d, err := c.GetDialogues(ctx); err != nil || d[0].Opponent.Name != "Х" {
		t.Fatalf("GetDialogues: %v", err)
	}
	if l, err := c.GetGroupChat(ctx); err != nil || l != "https://chat" {
		t.Fatalf("GetGroupChat: %v %q", err, l)
	}
	if r, err := c.GetAppRequests(ctx); err != nil || r[0].FilesOutput[0].FName != "f" {
		t.Fatalf("GetAppRequests: %v", err)
	}
	if _, err := c.GetAdminLinks(ctx); err != nil {
		t.Fatalf("GetAdminLinks: %v", err)
	}
	if ad, err := c.GetAppData(ctx); err != nil || ad.Orders[0].Number != "1" || ad.DivisionsAll[0].Name != "n" {
		t.Fatalf("GetAppData: %v", err)
	}
	if docs, err := c.GetDocList(ctx); err != nil || docs[0].Name != "Док" {
		t.Fatalf("GetDocList: %v", err)
	}
	if al, err := c.GetAlerts(ctx); err != nil || al[0].Title != "T" {
		t.Fatalf("GetAlerts: %v", err)
	}
	if pa, err := c.GetProjectActivity(ctx); err != nil || pa.Raiting != "10" {
		t.Fatalf("GetProjectActivity: %v", err)
	}
	if g, err := c.GetGroups4ChangeGroup(ctx); err != nil || len(g) != 2 {
		t.Fatalf("GetGroups4ChangeGroup: %v", err)
	}
	if m, err := c.GetMedicalCertificateRequest(ctx); err != nil || !m.IsAvailable {
		t.Fatalf("GetMedicalCertificateRequest: %v", err)
	}
	if h, err := c.GetHighComfortRequest(ctx); err != nil || !h.IsAvailable {
		t.Fatalf("GetHighComfortRequest: %v", err)
	}
	if dp, err := c.GetDPORequest(ctx); err != nil || !dp.CanSelect {
		t.Fatalf("GetDPORequest: %v", err)
	}
	if gr, err := c.GetGroups(ctx, "221", 1, 30); err != nil || gr.Items[0] != "221-321" {
		t.Fatalf("GetGroups: %v", err)
	}
	if dv, err := c.GetDivisions(ctx, "ИЦ", 1); err != nil || dv.Items[0] != "ИЦТМ" {
		t.Fatalf("GetDivisions: %v", err)
	}
	if st, err := c.GetStudents(ctx, "", "221", 1, 3); err != nil || st.Items[0].FIO != "Иванов" {
		t.Fatalf("GetStudents: %v", err)
	}
}

func TestGetMyRoles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != ServiceLK+"/role/me" || r.Header.Get("Authorization") != "Bearer J1" {
			http.Error(w, "bad", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"Id":"42","Apps":{"Lk":{"Roles":[{"Name":"user"}]}}}}`))
	}))
	defer srv.Close()

	c := New(WithAPIBaseURL(srv.URL))
	c.SetTokens(Tokens{JWT: "J1"})
	ri, err := c.GetMyRoles(context.Background())
	if err != nil || ri.ID != "42" || ri.RoleNames()[0] != "user" {
		t.Fatalf("GetMyRoles: %v %+v", err, ri)
	}
}
