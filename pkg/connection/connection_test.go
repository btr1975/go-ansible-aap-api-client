package connection

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestConnectionRequests(t *testing.T) {
	var seen []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		if r.URL.Path == "/api/v2/bad" || r.URL.Path == "/related/bad" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("bad"))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer s.Close()
	c, err := NewConnection(s.URL, "u", "p", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if c.APIVersion != "/api/v2" || c.Headers["Content-Type"] != "application/json" || !c.transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("constructor")
	}
	for _, tc := range []struct {
		name, method, uri string
		fn                func() (*http.Response, error)
	}{
		{"get", "GET", "ok", func() (*http.Response, error) { return c.Get("ok", map[string]string{"x": "1"}) }},
		{"related get", "GET", "/related/ok?name=x", func() (*http.Response, error) { return c.GetFromRelated("/related/ok?name=x") }},
		{"post", "POST", "ok", func() (*http.Response, error) { return c.Post("ok", []byte("p")) }},
		{"related post", "POST", "/related/ok", func() (*http.Response, error) { return c.PostFromRelated("/related/ok", []byte("p")) }},
		{"patch", "PATCH", "ok", func() (*http.Response, error) { return c.Patch("ok", []byte("p")) }},
		{"delete", "DELETE", "ok", func() (*http.Response, error) { return c.Delete("ok", []byte("p")) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, e := tc.fn()
			if e != nil {
				t.Fatal(e)
			}
			r.Body.Close()
		})
	}
	for _, fn := range []func() (*http.Response, error){
		func() (*http.Response, error) { return c.Get("bad", nil) },
		func() (*http.Response, error) { return c.GetFromRelated("/related/bad") },
		func() (*http.Response, error) { return c.Post("bad", nil) },
		func() (*http.Response, error) { return c.PostFromRelated("/related/bad", nil) },
		func() (*http.Response, error) { return c.Patch("bad", nil) },
		func() (*http.Response, error) { return c.Delete("bad", nil) },
	} {
		if _, e := fn(); e == nil || !strings.Contains(e.Error(), "detail: bad") {
			t.Error(e)
		}
	}
	if len(seen) != 12 {
		t.Fatalf("requests=%d", len(seen))
	}
}

func TestConnectionHelpersAndTLS(t *testing.T) {
	c, err := NewConnection("http://example.test/base?old=x", "u", "p", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.buildURL("resource", map[string]string{"a": "b"}); got != "http://example.test/base/api/v2/resource?a=b&old=x" {
		t.Fatal(got)
	}
	if c.BaseURL.RawQuery != "old=x" {
		t.Fatal(c.BaseURL)
	}
	if got, err := c.removeQueryParams("http://x/path?name=a&keep=b", "name"); err != nil || got != "http://x/path?keep=b" {
		t.Fatal(got)
	}
	if _, err := c.removeQueryParams("http://x/path/%zz", "name"); err == nil {
		t.Fatal("expected URL parse error")
	}

	if !c.checkOK(&http.Response{StatusCode: 299}) || c.checkOK(&http.Response{StatusCode: 300}) {
		t.Fatal("checkOK")
	}
	r, err := c.createRequest("POST", "http://x", bytes.NewBufferString("x"))
	if err != nil || r.Header.Get("Content-Type") != "application/json" {
		t.Fatal(err)
	}
	if _, err := c.createRequest("GET", "://bad", nil); err == nil {
		t.Fatal("expected request error")
	}
	c.BaseURL = &url.URL{Scheme: "http", Host: "%"}
	if _, err := c.Get("x", nil); err == nil {
		t.Fatal("expected invalid request URL error")
	}
	if _, err := NewConnection("://bad", "", "", false, ""); err == nil {
		t.Fatal("expected URL error")
	}
	verified, err := NewConnection("http://x", "", "", true, "")
	if err != nil {
		t.Fatal(err)
	}
	if verified.transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("verify")
	}
	if _, err := verified.createTLSConfig(true, "does-not-exist"); err == nil {
		t.Fatal("cert error")
	}
	if _, err := verified.createTLSConfig(true, writeBadPEM(t)); err == nil {
		t.Fatal("pem error")
	}
}

func TestGetDoesNotPersistQueryParams(t *testing.T) {
	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c, err := NewConnection(server.URL, "u", "p", false, "")
	if err != nil {
		t.Fatal(err)
	}

	response, err := c.Get("resource", map[string]string{"name": "first"})
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	response, err = c.Get("resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	if len(queries) != 2 {
		t.Fatalf("queries = %v", queries)
	}
	if queries[0] != "name=first" {
		t.Fatalf("first query = %q", queries[0])
	}
	if queries[1] != "" {
		t.Fatalf("second query = %q", queries[1])
	}
}

func writeBadPEM(t *testing.T) string {
	t.Helper()
	f, err := os.CreateTemp(".", "connection-cert-*.pem")
	if err != nil {
		t.Fatal(err)
	}
	name := f.Name()
	_, _ = io.WriteString(f, "bad")
	_ = f.Close()
	t.Cleanup(func() { _ = os.Remove(name) })
	return name
}

func TestTLSConfigNoVerify(t *testing.T) {
	c := &Connection{}
	cfg, err := c.createTLSConfig(false, "")
	if err != nil || !cfg.InsecureSkipVerify {
		t.Fatal(err)
	}

	_ = tls.VersionTLS13
}

func TestConnectionTransportErrors(t *testing.T) {
	c, err := NewConnection("http://127.0.0.1:1", "u", "p", false, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []func() error{
		func() error { _, e := c.Get("x", nil); return e },
		func() error { _, e := c.GetFromRelated("/x"); return e },
		func() error { _, e := c.Post("x", nil); return e },
		func() error { _, e := c.PostFromRelated("/x", nil); return e },
		func() error { _, e := c.Patch("x", nil); return e },
		func() error { _, e := c.Delete("x", nil); return e },
	} {
		if call() == nil {
			t.Fatal("expected transport error")
		}
	}
}

func TestConnectionOptionsAndContext(t *testing.T) {
	customClient := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			if err := request.Context().Err(); err != nil {
				return nil, err
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{}`)),
				Header:     make(http.Header),
				Request:    request,
			}, nil
		}),
	}

	connection, err := NewConnection(
		"http://example.test",
		"u",
		"p",
		false,
		"",
		ConnectionOptions{HTTPClient: customClient},
	)
	if err != nil {
		t.Fatal(err)
	}
	if connection.client != customClient {
		t.Fatal("custom HTTP client was not used")
	}

	response, err := connection.GetContext(context.Background(), "resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := connection.GetContext(canceled, "resource", nil); err == nil {
		t.Fatal("expected context cancellation error")
	}

	timeoutConnection, err := NewConnection(
		"http://example.test",
		"u",
		"p",
		false,
		"",
		ConnectionOptions{Timeout: 2 * time.Second},
	)
	if err != nil {
		t.Fatal(err)
	}
	if timeoutConnection.client.Timeout != 2*time.Second {
		t.Fatalf("timeout = %s", timeoutConnection.client.Timeout)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}
