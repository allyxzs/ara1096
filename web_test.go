package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"agente":"ara1096"`) || !strings.Contains(body, `"porta":10960`) {
		t.Fatal(body)
	}
}

func TestDemoAndRecommend(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"catalog_size":12`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"sun_hours":8,"space_m2":12,"container":"bed","water_l_per_day":30,"experience":"advanced"}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/recommend", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"excellent"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/recommend", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/recommend",
		strings.NewReader(`{"sun_hours":5,"space_m2":1,"container":"roof","water_l_per_day":1,"experience":"beginner"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad container should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1096") {
		t.Fatal("page")
	}
}
