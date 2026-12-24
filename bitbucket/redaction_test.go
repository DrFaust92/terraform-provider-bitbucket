package bitbucket

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/DrFaust92/bitbucket-go-client"
)

// captureLog redirects the standard logger for the duration of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestProviderSecretsAreSensitive(t *testing.T) {
	s := Provider().Schema
	for _, k := range []string{"password", "oauth_client_secret", "oauth_token"} {
		if !s[k].Sensitive {
			t.Errorf("provider attribute %q should be Sensitive", k)
		}
	}
}

func TestClientDoDoesNotLogPayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	logs := captureLog(t)
	c := &Client{HTTPClient: srv.Client(), BaseURL: srv.URL + "/"}
	res, err := c.Post("2.0/repositories/ws/repo/hooks", bytes.NewBufferString(`{"secret":"hunter2"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	if strings.Contains(logs.String(), "hunter2") {
		t.Errorf("request payload was logged:\n%s", logs)
	}
}

func TestClientDoErrorIncludesMethodAndEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"error","error":{"message":"Repository not found"}}`))
	}))
	defer srv.Close()

	c := &Client{HTTPClient: srv.Client(), BaseURL: srv.URL + "/"}
	_, err := c.Get("2.0/repositories/ws/repo")
	if err == nil {
		t.Fatal("expected an error")
	}
	if got, want := err.Error(), "API Error: 404 GET 2.0/repositories/ws/repo Repository not found"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestClientDoTransportErrorIncludesMethodAndEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close()

	c := &Client{HTTPClient: &http.Client{}, BaseURL: srv.URL + "/"}
	_, err := c.Delete("2.0/repositories/ws/repo")
	if err == nil || !strings.HasPrefix(err.Error(), "DELETE 2.0/repositories/ws/repo: ") {
		t.Errorf("got %v, want an error naming the request", err)
	}
}

func TestHandleClientErrorIncludesRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"error","error":{"message":"Repository not found"}}`))
	}))
	defer srv.Close()

	conf := bitbucket.NewConfiguration()
	conf.HTTPClient = srv.Client()
	conf.BasePath = srv.URL + "/2.0"
	api := bitbucket.NewAPIClient(conf)

	_, res, err := api.PipelinesApi.GetPipelineVariableForWorkspace(context.Background(), "ws", "{u}")
	got := handleClientError(res, err)
	if got == nil {
		t.Fatal("expected an error")
	}
	if want := "GET /2.0/workspaces/ws/pipelines-config/variables/{u}: 404 Not Found: Repository not found"; got.Error() != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
