package domain

import (
	"errors"
	"testing"
	"time"
)

func TestValidateURLs(t *testing.T) {
	tests := []struct {
		name    string
		urls    []string
		wantErr bool
	}{
		{name: "valid http", urls: []string{"http://example.com"}},
		{name: "valid https", urls: []string{"https://go.dev"}},
		{name: "empty list", urls: nil, wantErr: true},
		{name: "empty url", urls: []string{""}, wantErr: true},
		{name: "invalid scheme", urls: []string{"ftp://example.com"}, wantErr: true},
		{name: "invalid syntax", urls: []string{"not-a-url"}, wantErr: true},
		{name: "too many", urls: makeURLs(101), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURLs(tt.urls)
			if tt.wantErr && err == nil {
				t.Fatal("erreur attendue")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("erreur inattendue: %v", err)
			}
			if tt.wantErr {
				var validationErr ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("erreur de validation attendue, obtenu %T", err)
				}
			}
		})
	}
}

func TestNormalizeOptions(t *testing.T) {
	tests := []struct {
		name    string
		input   Options
		want    Options
		wantErr bool
	}{
		{name: "defaults", input: Options{}, want: Options{Concurrency: 8, TimeoutMS: 5000}},
		{name: "custom", input: Options{Concurrency: 4, TimeoutMS: 2000}, want: Options{Concurrency: 4, TimeoutMS: 2000}},
		{name: "concurrency too low", input: Options{Concurrency: -1, TimeoutMS: 1000}, wantErr: true},
		{name: "concurrency too high", input: Options{Concurrency: 51, TimeoutMS: 1000}, wantErr: true},
		{name: "timeout too low", input: Options{Concurrency: 1, TimeoutMS: 99}, wantErr: true},
		{name: "timeout too high", input: Options{Concurrency: 1, TimeoutMS: 30001}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeOptions(tt.input)
			if tt.wantErr && err == nil {
				t.Fatal("erreur attendue")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("erreur inattendue: %v", err)
			}
			if got != tt.want {
				t.Fatalf("options = %+v, attendu %+v", got, tt.want)
			}
		})
	}
}

func TestAggregateSummary(t *testing.T) {
	startedAt := time.Now().Add(-25 * time.Millisecond)
	results := []CheckResult{
		{URL: "https://go.dev", OK: true},
		{URL: "https://example.invalid", OK: false},
		{URL: "https://example.com", OK: true},
	}

	got := AggregateSummary(results, startedAt)
	if got.Total != 3 || got.Up != 2 || got.Down != 1 {
		t.Fatalf("resume incorrect: %+v", got)
	}
	if got.DurationMS <= 0 {
		t.Fatalf("duration_ms doit etre positif, obtenu %d", got.DurationMS)
	}
}

func makeURLs(n int) []string {
	urls := make([]string, n)
	for i := range urls {
		urls[i] = "https://example.com"
	}
	return urls
}
