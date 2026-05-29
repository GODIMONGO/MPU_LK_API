package mpulk

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLogin_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/lk_api.php", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if r.PostForm.Get("ulogin") != "u@e.com" || r.PostForm.Get("upassword") != "pw" {
			http.Error(w, "", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"T1","jwt":"J1","jwt_refresh":"R1"}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {}) // PHP-сессия
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := New(WithLKBaseURL(srv.URL))
	tk, err := c.Login(context.Background(), "u@e.com", "pw")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if tk.Token != "T1" || tk.JWT != "J1" || tk.JWTRefresh != "R1" {
		t.Fatalf("unexpected tokens: %+v", tk)
	}
	if !c.IsAuthenticated() {
		t.Fatal("expected authenticated")
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest) // как реальный сервер
	}))
	defer srv.Close()

	c := New(WithLKBaseURL(srv.URL))
	_, err := c.Login(context.Background(), "x", "y")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_PasswordExpired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"AD_pwd_expired":true,"AD_domain":"students"}`))
	}))
	defer srv.Close()

	c := New(WithLKBaseURL(srv.URL))
	_, err := c.Login(context.Background(), "x", "y")
	var pe *PasswordExpiredError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *PasswordExpiredError, got %v", err)
	}
	if pe.ADDomain != "students" {
		t.Fatalf("domain: %q", pe.ADDomain)
	}
}

func TestGetUser(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/lk_api.php", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "T1" {
			http.Error(w, "bad token", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":{"name":"Иван","surname":"Петров","patronymic":"С","is_token_valid":true,"group":"221-321"}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := New(WithLKBaseURL(srv.URL))
	c.SetTokens(Tokens{Token: "T1"})

	u, err := c.GetUser(context.Background())
	if err != nil {
		t.Fatalf("getUser: %v", err)
	}
	if u.Surname != "Петров" || !u.IsTokenValid {
		t.Fatalf("unexpected user: %+v", u)
	}
	if _, ok := u.Raw["group"]; !ok {
		t.Fatal("expected raw field 'group'")
	}
}

func TestGetUser_NotAuthenticated(t *testing.T) {
	c := New()
	if _, err := c.GetUser(context.Background()); !errors.Is(err, ErrNotAuthenticated) {
		t.Fatalf("expected ErrNotAuthenticated, got %v", err)
	}
}

func TestRefreshToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"J2","refresh_token":"R2"}`))
	}))
	defer srv.Close()

	c := New(WithAPIBaseURL(srv.URL))
	c.SetTokens(Tokens{JWTRefresh: "R1"})

	if err := c.RefreshToken(context.Background()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if tk := c.Tokens(); tk.JWT != "J2" || tk.JWTRefresh != "R2" {
		t.Fatalf("unexpected tokens: %+v", tk)
	}
}
