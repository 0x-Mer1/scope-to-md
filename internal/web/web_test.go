package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func server(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/engagements/example-program/changelog.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"changelogs":[{"id":"old-version","changelogState":null},
			{"id":"current-version","changelogState":"Latest"}]}`)
	})
	mux.HandleFunc("/engagements/example-program/changelog/current-version.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"statusLabel":"In progress","lastTransitionAt":"2026-08-11T18:01:00.237Z",
			"data":{"scope":[{"name":"Core","targets":[
			{"id":"t1","uri":"https://news.example.com","name":"News Example"},
			{"id":"t2","uri":"","name":"App Example"}]}]}}`)
	})
	mux.HandleFunc("/engagements/example-program/statistics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"rewardedVulnerabilities":21,"averagePayout":"$757.35","validationWithin":"13 days"}`)
	})
	return httptest.NewServer(mux)
}

func TestFetchReadsURIsAndStatistics(t *testing.T) {
	srv := server(t)
	defer srv.Close()
	info := New(Config{BaseURL: srv.URL}).Fetch(context.Background(), "example-program")
	if got := info.TargetURIs["t1"]; got != "https://news.example.com" {
		t.Errorf("t1 uri = %q", got)
	}
	if _, ok := info.TargetURIs["t2"]; ok {
		t.Error("a target without a URI must not be recorded")
	}
	if info.StatusLabel != "In progress" {
		t.Errorf("status = %q", info.StatusLabel)
	}
	if info.Statistics == nil || info.Statistics.RewardedVulnerabilities != 21 {
		t.Fatalf("statistics = %+v", info.Statistics)
	}
	if info.Statistics.AveragePayout != "$757.35" || info.Statistics.ValidationWithin != "13 days" {
		t.Errorf("statistics = %+v", info.Statistics)
	}
	if len(info.Notes) != 0 {
		t.Errorf("unexpected notes: %v", info.Notes)
	}
}

func TestFetchRecordsFailureWithoutFailing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	info := New(Config{BaseURL: srv.URL}).Fetch(context.Background(), "missing-program")
	if len(info.Notes) == 0 {
		t.Fatal("a failure must be recorded as a note")
	}
	if len(info.TargetURIs) != 0 {
		t.Errorf("no URIs expected, got %v", info.TargetURIs)
	}
}
