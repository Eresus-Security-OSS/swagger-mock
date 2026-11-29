package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/eresus-security-oss/swagger-mock/internal/config"
	"github.com/eresus-security-oss/swagger-mock/internal/server"
)

func TestUsersOrdersExampleSharesUser(t *testing.T) {
	cfg, err := config.Load(filepath.Join("..", "..", "examples", "users-orders", "swagger-mock.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler := server.New(cfg)

	type user struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	var gotUser user
	var gotOrder struct {
		ID   int  `json:"id"`
		User user `json:"user"`
	}
	for _, request := range []struct {
		path string
		body any
	}{
		{"/users/1", &gotUser},
		{"/orders/7", &gotOrder},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, request.path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d, body %s", request.path, recorder.Code, recorder.Body)
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), request.body); err != nil {
			t.Fatalf("GET %s: decode response: %v", request.path, err)
		}
	}

	if gotUser.ID != 1 || gotUser.Name == "" {
		t.Fatalf("GET /users/1: expected user 1 with a name, got %+v", gotUser)
	}
	if gotOrder.ID != 7 || gotOrder.User != gotUser {
		t.Fatalf("GET /orders/7: expected order 7 with user %+v, got %+v", gotUser, gotOrder)
	}
}
