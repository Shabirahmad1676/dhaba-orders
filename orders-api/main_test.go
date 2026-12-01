package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var response map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if response["status"] != "ok" {
		t.Fatalf("expected health status ok, got %q", response["status"])
	}
}

func TestOrdersEndpointsUseMemoryWithoutDatabase(t *testing.T) {
	originalOrders := orders
	originalDB := db
	orders = []Order{{ID: 1, Item: "Chicken Karahi", Status: "ready"}}
	db = nil
	defer func() {
		orders = originalOrders
		db = originalDB
	}()

	handler := newHandler()
	postReq := httptest.NewRequest(http.MethodPost, "/api/orders", strings.NewReader(`{"item":"Paneer Tikka"}`))
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusCreated {
		t.Fatalf("expected POST status 201, got %d", postRec.Code)
	}
	var created Order
	if err := json.NewDecoder(postRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created order: %v", err)
	}
	if created.ID != 2 || created.Item != "Paneer Tikka" || created.Status != "new" {
		t.Fatalf("unexpected created order: %+v", created)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/orders", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected GET status 200, got %d", getRec.Code)
	}
	var result []Order
	if err := json.NewDecoder(getRec.Body).Decode(&result); err != nil {
		t.Fatalf("decode orders: %v", err)
	}
	if len(result) != 2 || result[1] != created {
		t.Fatalf("unexpected order list: %+v", result)
	}
}

func TestOrdersEndpointRejectsUnsupportedMethods(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/api/orders", nil)
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
	if rec.Header().Get("Allow") != "GET, POST" {
		t.Fatalf("expected Allow header GET, POST, got %q", rec.Header().Get("Allow"))
	}
}
