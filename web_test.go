package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara1236" || h["porta"] != float64(12360) {
		t.Fatalf("health %v", h)
	}
	resp, err = http.Post(srv.URL+"/api/diagnose", "application/json",
		strings.NewReader(`{"assets":[{"id":"X","name":"x","failures30d":1,"mttrHours":1,"downtimeHours":1,"spareWaitHours":0,"repeatFailurePct":0,"ageYears":1}]}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("diagnose %v %v", resp, err)
	}
}
