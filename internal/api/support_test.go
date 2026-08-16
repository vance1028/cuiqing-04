package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cuiqing/internal/api"
	"cuiqing/internal/card"
	"cuiqing/internal/chill"
	"cuiqing/internal/hatch"
	"cuiqing/internal/place"
	"cuiqing/internal/probe"
	"cuiqing/internal/report"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
	"cuiqing/internal/sweep"
)

// newServer builds a server on the demo data set.
func newServer(t *testing.T) (*api.Server, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	chills := chill.New(st)
	places := place.New(st)
	cards := card.New(st, chills)
	hatches := hatch.New(st)
	probes := probe.New(st)
	sweeps := sweep.New(st, probes)

	return api.NewServer(api.Deps{
		Store:  st,
		Chill:  chills,
		Place:  places,
		Card:   cards,
		Hatch:  hatches,
		Probe:  probes,
		Sweep:  sweeps,
		Report: report.New(st, chills, places, cards, hatches, probes, sweeps),
	}), st
}

// do runs one request against the server without a keeper header.
func do(t *testing.T, server *api.Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, server, method, target, body, "")
}

// asKeeper runs one request against the server as a named keeper.
func asKeeper(t *testing.T, server *api.Server, method, target, body, keeper string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, server, method, target, body, keeper)
}

// send runs one request, putting a keeper header on it when one is given.
func send(t *testing.T, server *api.Server, method, target, body, keeper string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if keeper != "" {
		req.Header.Set(api.KeeperHeader, keeper)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	return rec
}

// getJSON runs a GET and decodes the response into target.
func getJSON(t *testing.T, server *api.Server, path string, target any) *httptest.ResponseRecorder {
	t.Helper()
	rec := do(t, server, http.MethodGet, path, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s answered %d: %s", path, rec.Code, rec.Body.String())
	}
	if target != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
			t.Fatalf("GET %s: decode %s: %v", path, rec.Body.String(), err)
		}
	}
	return rec
}

// postJSON runs a POST as a keeper and insists on a status code.
func postJSON(t *testing.T, server *api.Server, path, body, keeper string, want int, target any) *httptest.ResponseRecorder {
	t.Helper()
	rec := asKeeper(t, server, http.MethodPost, path, body, keeper)
	if rec.Code != want {
		t.Fatalf("POST %s answered %d, want %d: %s", path, rec.Code, want, rec.Body.String())
	}
	if target != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
			t.Fatalf("POST %s: decode %s: %v", path, rec.Body.String(), err)
		}
	}
	return rec
}

// errorBody is the shape the server writes for a failure.
type errorBody struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// decodeError decodes a failure response.
func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode the failure %s: %v", rec.Body.String(), err)
	}
	return body
}

// listBody is the shape the server writes for a listing.
type listBody struct {
	Count int             `json:"count"`
	Items json.RawMessage `json:"items"`
}
