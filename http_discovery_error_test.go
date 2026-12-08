package mmmcp_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/obot-platform/mmmcp"
	"github.com/obot-platform/mmmcp/component"
	"github.com/obot-platform/mmmcp/config"
)

func TestDiscoveryErrorResponse(t *testing.T) {
	for _, mode := range []string{"absent", "unhandled", "handled"} {
		t.Run(mode, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "untrusted diagnostic body", http.StatusForbidden)
			}))
			t.Cleanup(upstream.Close)
			servers := []config.Server{{Name: "fixed", URL: upstream.URL}}
			calls := 0
			opts := mmmcp.Options{}
			if mode != "absent" {
				opts.DiscoveryErrorResponse = func(w http.ResponseWriter, _ *http.Request, err error) bool {
					calls++
					var rejection *component.HTTPError
					if !errors.As(err, &rejection) || rejection.StatusCode != http.StatusForbidden {
						t.Fatal("callback did not receive typed rejection")
					}
					if mode == "unhandled" {
						return false
					}
					http.Error(w, "upstream unavailable", http.StatusBadGateway)
					return true
				}
			}
			composite, err := mmmcp.New(t.Context(), &config.Config{}, opts)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := composite.Close(); err != nil {
					t.Error(err)
				}
			})
			request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(
				`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Accept", "application/json, text/event-stream")
			request = request.WithContext(mmmcp.ContextWithConfig(request.Context(), &config.Config{Servers: servers}))
			recorder := httptest.NewRecorder()
			composite.HTTPHandler().ServeHTTP(recorder, request)
			wantStatus, wantBody := http.StatusInternalServerError, "frontend identity unavailable\n"
			if mode == "handled" {
				wantStatus, wantBody = http.StatusBadGateway, "upstream unavailable\n"
			}
			if recorder.Code != wantStatus || recorder.Body.String() != wantBody || recorder.Header().Get("WWW-Authenticate") != "" {
				t.Fatal("unexpected discovery response or false OAuth challenge")
			}
			if mode != "absent" && calls != 1 {
				t.Fatal("callback must run exactly once")
			}
		})
	}
}

func TestDiscoveryErrorCallbackCanLeaveOAuthUnchanged(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Bearer error="insufficient_scope", scope="read"`)
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(upstream.Close)
	composite, err := mmmcp.New(t.Context(), &config.Config{}, mmmcp.Options{
		DiscoveryErrorResponse: func(_ http.ResponseWriter, _ *http.Request, err error) bool {
			if len(component.AuthorizationErrors(err)) == 0 {
				t.Fatal("expected OAuth discovery failure")
			}
			return false
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := composite.Close(); err != nil {
			t.Error(err)
		}
	})
	r := httptest.NewRequest(http.MethodPost, "/mcp", io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	r = r.WithContext(mmmcp.ContextWithConfig(r.Context(), &config.Config{Servers: []config.Server{{Name: "oauth", URL: upstream.URL}}}))
	w := httptest.NewRecorder()
	composite.HTTPHandler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden || w.Header().Get("WWW-Authenticate") == "" {
		t.Fatal("unhandled OAuth failure lost its challenge")
	}
}
