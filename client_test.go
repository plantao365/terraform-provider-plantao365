package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientHeadersAndErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer p365_x" || r.Header.Get("X-Requested-With") != "plantao360" {
			t.Errorf("headers: %v", r.Header)
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"role_not_found","message":"Papel não encontrado"}`))
	}))
	defer srv.Close()

	err := newClient(srv.URL+"/", "p365_x").do(context.Background(), "GET", "/api/roles/1", "", nil, nil)
	if !notFound(err) {
		t.Fatalf("esperado not found, veio %v", err)
	}
}
