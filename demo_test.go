package plugindemo_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	plugindemo "github.com/Xu-pixel/req-body"
)

func TestRewriteRequestBody(t *testing.T) {
	cfg := plugindemo.CreateConfig()
	cfg.OldKey = "old"
	cfg.NewKey = "new"

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		data, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		_ = req.Body.Close()

		var m map[string]interface{}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, ok := m["old"]; ok {
			t.Fatalf("expected key 'old' to be removed")
		}
		if v, ok := m["new"]; !ok || v != "value" {
			t.Fatalf("expected key 'new' to be 'value', got %v, ok=%v", v, ok)
		}
	})

	handler, err := plugindemo.New(ctx, next, cfg, "req-body")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	body := map[string]interface{}{"old": "value", "x": 1}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://localhost", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	handler.ServeHTTP(recorder, req)
}
