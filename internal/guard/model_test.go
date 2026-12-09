package guard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCompatibleModelAPI(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sample-local-token" {
			t.Error("missing auth")
		}
		var in map[string]any
		if r.Method == "POST" {
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in["model"] != "small" {
				t.Error("invalid model request", err)
			}
		}
		switch r.URL.Path {
		case "/v1/models":
			if r.Method != "GET" {
				t.Error(r.Method)
			}
			w.Write([]byte(`{"data":[{"id":"small"},{"id":"embed"}]}`))
		case "/v1/chat/completions":
			if in["response_format"].(map[string]any)["type"] != "json_schema" || in["messages"] == nil {
				t.Error("missing schema or messages")
			}
			w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
		case "/v1/embeddings":
			if in["encoding_format"] != "float" {
				t.Error("non-numeric embedding format")
			}
			w.Write([]byte(`{"data":[{"index":1,"embedding":[0,1]},{"index":0,"embedding":[1,0]}]}`))
		default:
			t.Fatal(r.URL.Path)
		}
	}))
	defer s.Close()
	ctx := context.Background()
	m := LocalModel{Provider: "openai", Endpoint: s.URL + "/v1/", Model: "small", APIKey: "sample-local-token"}
	if ids, err := m.Models(ctx); err != nil || !reflect.DeepEqual(ids, []string{"embed", "small"}) {
		t.Fatal(ids, err)
	}
	if text, err := m.chat(ctx, "{}", nil); err != nil || text != "ok" {
		t.Fatal(text, err)
	}
	if v, err := m.embeddings(ctx, []string{"a", "b"}); err != nil || !reflect.DeepEqual(v, [][]float64{{1, 0}, {0, 1}}) {
		t.Fatal(v, err)
	}
}

func TestModelResponseAndOriginChecks(t *testing.T) {
	for _, endpoint := range []string{"https://example.com/v1", "http://user@localhost/v1", "http://localhost/v1?token=hidden", "http://localhost/a/../v1", "http://localhost/v1%2Fmodels"} {
		if _, err := (LocalModel{Provider: "openai", Endpoint: endpoint}).baseURL(); err == nil {
			t.Errorf("accepted %s", endpoint)
		}
	}
	for _, data := range []string{`{"data":[]}`, `{"data":[{"embedding":[1]}]}`, `{"data":[{"index":1,"embedding":[1]}]}`, `{"data":[{"index":0,"embedding":[]}]}`} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(data)) }))
		if _, err := (LocalModel{Provider: "openai", Endpoint: s.URL, Model: "test"}).embeddings(context.Background(), []string{"one"}); err == nil {
			t.Error("accepted invalid embedding response")
		}
		s.Close()
	}
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			http.Error(w, "unsupported format", 422)
			return
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["response_format"].(map[string]any)["type"] != "json_object" {
			t.Error("missing format fallback")
		}
		w.Write([]byte(`{"choices":[]}`))
	}))
	defer s.Close()
	if _, err := (LocalModel{Provider: "openai", Endpoint: s.URL, Model: "test"}).chat(context.Background(), "{}", nil); err == nil || calls != 2 {
		t.Fatal("empty completion accepted or missing fallback", err, calls)
	}
}
