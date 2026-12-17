package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"shoplist/configs"
	"shoplist/db"
	"strings"
	"testing"
	"time"
)

func TestAuthenticationRequired(t *testing.T) {
	r := NewRouter()
	for _, path := range []string{"/basket/", "/basket/1"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 400 && rec.Code != 401 {
			t.Fatalf("unauthenticated request returned %d", rec.Code)
		}
	}
}

func TestEmptyCredentials(t *testing.T) {
	r := NewRouter()
	for _, path := range []string{"/login", "/signup"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != 400 {
			t.Fatalf("empty form returned %d", rec.Code)
		}
	}
}

func TestBasketOwnershipAndCompletion(t *testing.T) {
	if os.Getenv("BASKET_INTEGRATION") != "1" {
		t.Skip("requires a disposable PostgreSQL database")
	}
	if len(configs.JWT_SECRET) < 32 || os.Getenv("BASKET_DATABASE_URL") == "" {
		t.Fatal("missing integration configuration")
	}
	db.Init()
	r := NewRouter()
	request := func(method, path, token, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
		} else {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s returned %d, want %d", method, path, rec.Code, want)
		}
		return rec.Body.String()
	}
	account := func(name string) string {
		id := fmt.Sprint(time.Now().UnixNano())
		form := url.Values{"username": {name + id}, "password": {id + name}}.Encode()
		request("POST", "/signup", "", form, 200)
		var auth struct{ Token string }
		body := request("POST", "/login", "", form, 200)
		if json.Unmarshal([]byte(body), &auth) != nil || auth.Token == "" {
			t.Fatal("login did not return a token")
		}
		return auth.Token
	}
	a, b := account("alice"), account("bob")
	request("POST", "/basket/", a, `{"data":"invalid"}`, 400)
	request("POST", "/basket/", a, `{"state":"INVALID"}`, 400)
	var row struct{ ID uint }
	created := request("POST", "/basket/", a, `{"data":"[1,2]","state":"PENDING"}`, 200)
	if json.Unmarshal([]byte(created), &row) != nil || row.ID == 0 {
		t.Fatal("missing basket ID")
	}
	path := fmt.Sprintf("/basket/%d", row.ID)

	if strings.TrimSpace(request("GET", "/basket/", b, "", 200)) != "[]" {
		t.Fatal("unexpected basket in second account")
	}
	request("GET", path, b, "", 404)
	request("PATCH", path, b, `{"data":"[]"}`, 400)
	if !strings.Contains(request("DELETE", path, b, "", 200), `"deleted":false`) {
		t.Fatal("second account removed a basket")
	}

	request("GET", "/basket/0", a, "", 400)
	request("PATCH", path, a, `{"data":"bad"}`, 400)
	request("PATCH", path, a, `{"data":"[3]"}`, 200)
	request("PATCH", path, a, `{"state":"COMPLETED"}`, 200)
	request("PATCH", path, a, `{"state":"PENDING"}`, 400)
	request("PATCH", path, a, `{"data":"[]"}`, 400)
	var result struct{ Data, State string }
	body := request("GET", path, a, "", 200)
	if json.Unmarshal([]byte(body), &result) != nil || result.Data != "[3]" || result.State != "COMPLETED" {
		t.Fatal("completion changed the contents or reopened the basket")
	}
	if !strings.Contains(request("DELETE", path, a, "", 200), `"deleted":true`) {
		t.Fatal("owner could not remove basket")
	}
	request("GET", path, a, "", 404)
}
