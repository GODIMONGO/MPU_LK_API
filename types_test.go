package mpulk

import (
	"encoding/json"
	"testing"
)

func TestFlexString_Unmarshal(t *testing.T) {
	cases := map[string]string{
		`"hello"`: "hello",
		`""`:      "",
		`false`:   "",
		`true`:    "true",
		`null`:    "",
		`42`:      "42",
		`3.14`:    "3.14",
	}
	for in, want := range cases {
		var fs FlexString
		if err := json.Unmarshal([]byte(in), &fs); err != nil {
			t.Errorf("unmarshal %s: %v", in, err)
			continue
		}
		if fs.String() != want {
			t.Errorf("unmarshal %s = %q, want %q", in, fs, want)
		}
	}
}

func TestFlexString_InStruct(t *testing.T) {
	// signed_user_date приходит то строкой, то false — обе формы должны парситься.
	var c1, c2 Contract
	if err := json.Unmarshal([]byte(`{"id":"1","signed_user_date":"2026-01-01"}`), &c1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"id":"1","signed_user_date":false}`), &c2); err != nil {
		t.Fatal(err)
	}
	if c1.SignedUserDate != "2026-01-01" || c2.SignedUserDate != "" {
		t.Fatalf("got %q / %q", c1.SignedUserDate, c2.SignedUserDate)
	}
}

func TestFlexString_Marshal(t *testing.T) {
	b, err := json.Marshal(FlexString("x"))
	if err != nil || string(b) != `"x"` {
		t.Fatalf("marshal = %s, %v", b, err)
	}
}

func TestFlexString_Int(t *testing.T) {
	if n, ok := FlexString("7").Int(); !ok || n != 7 {
		t.Fatalf("Int(7) = %d, %v", n, ok)
	}
	if _, ok := FlexString("x").Int(); ok {
		t.Fatal("Int(x) should fail")
	}
}

func TestRoleNames(t *testing.T) {
	var r RoleInfo
	_ = json.Unmarshal([]byte(`{"Id":"1","Apps":{"Lk":{"Roles":[{"Name":"user"},{"Name":"student"}]}}}`), &r)
	got := r.RoleNames()
	if len(got) != 2 || got[0] != "user" || got[1] != "student" {
		t.Fatalf("RoleNames = %v", got)
	}
	var nilRI *RoleInfo
	if nilRI.RoleNames() != nil {
		t.Fatal("nil RoleInfo should return nil")
	}
}

func TestPageGeneric(t *testing.T) {
	var p Page[Student]
	body := `{"pages":"2","per_page":"3","current_page":"1","items":[{"id":"5","fio":"Иванов","group":"221"}]}`
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatal(err)
	}
	if p.Pages != "2" || len(p.Items) != 1 || p.Items[0].FIO != "Иванов" {
		t.Fatalf("unexpected page: %+v", p)
	}
}
