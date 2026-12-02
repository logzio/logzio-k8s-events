package common

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestHealthHandlerFailsUntilSynced(t *testing.T) {
	var synced atomic.Bool
	handler := NewHealthHandler(synced.Load)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, HealthPath, nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("before sync: got %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}

	synced.Store(true)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, HealthPath, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("after sync: got %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestHealthHandlerServesOnlyItsPath(t *testing.T) {
	handler := NewHealthHandler(func() bool { return true })

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("got %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestStartHealthServerServesOverTheNetwork(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	listener.Close()
	t.Setenv("HEALTH_PORT", port)

	var synced atomic.Bool
	StartHealthServer(synced.Load)
	get := func() int {
		response, err := http.Get("http://127.0.0.1:" + port + HealthPath)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		return response.StatusCode
	}
	if code := get(); code != http.StatusServiceUnavailable {
		t.Fatalf("before sync: got %d, want %d", code, http.StatusServiceUnavailable)
	}
	synced.Store(true)
	if code := get(); code != http.StatusOK {
		t.Fatalf("after sync: got %d, want %d", code, http.StatusOK)
	}
}
