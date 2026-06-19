package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPCheckerSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	result := NewHTTPChecker(server.Client()).Check(context.Background(), server.URL)
	if !result.OK {
		t.Fatalf("ok attendu, obtenu %+v", result)
	}
	if result.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", result.StatusCode)
	}
	if result.Error != "" {
		t.Fatalf("erreur inattendue: %s", result.Error)
	}
}

func TestHTTPCheckerServerErrorIsDownWithoutErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	result := NewHTTPChecker(server.Client()).Check(context.Background(), server.URL)
	if result.OK {
		t.Fatalf("down attendu, obtenu %+v", result)
	}
	if result.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d", result.StatusCode)
	}
	if result.Error != "" {
		t.Fatalf("error doit rester vide pour une reponse HTTP recue: %s", result.Error)
	}
}

func TestHTTPCheckerTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	result := NewHTTPChecker(server.Client()).Check(ctx, server.URL)
	if result.OK {
		t.Fatalf("down attendu, obtenu %+v", result)
	}
	if result.Error == "" {
		t.Fatalf("message d'erreur attendu")
	}
}
