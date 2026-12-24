package httptransport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kit/log"

	"github.com/triddov/event-service/implementation"
	"github.com/triddov/event-service/repository"
	"github.com/triddov/event-service/transport"
)

func newTestServer() *httptest.Server {
	logger := log.NewNopLogger()
	svc := implementation.NewService(repository.NewMemoryRepository(), logger)
	return httptest.NewServer(NewService(transport.MakeEndpoints(svc), logger))
}

func TestHTTPFlow(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	body := `{"title":"Concert","venue":"Hall","event_date":1798000000,"ticket_price":2500,"tickets_left":1}`
	resp, err := http.Post(srv.URL+"/events", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || created.ID == "" {
		t.Fatalf("create: status=%d id=%q", resp.StatusCode, created.ID)
	}

	checks := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/events/" + created.ID, http.StatusOK},
		{http.MethodPost, "/events/" + created.ID + "/buy", http.StatusOK},
		{http.MethodPost, "/events/" + created.ID + "/buy", http.StatusConflict},
		{http.MethodGet, "/events/unknown", http.StatusNotFound},
	}
	for _, c := range checks {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != c.status {
			t.Errorf("%s %s: status=%d, want %d", c.method, c.path, resp.StatusCode, c.status)
		}
	}
}

func TestHTTPBadRequest(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/events", "application/json", strings.NewReader("{bad json"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status=%d, want 400", resp.StatusCode)
	}
}
