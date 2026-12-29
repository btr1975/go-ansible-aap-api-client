package hosts

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type hostConn struct {
	body string
	err  error
	got  string
}

func (c *hostConn) resp() *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(ioRead(c.body))}
}
func (c *hostConn) Get(uri string, p map[string]string) (*http.Response, error) {
	c.got = uri
	return c.respOrErr()
}
func (c *hostConn) GetFromRelated(string) (*http.Response, error)          { return c.respOrErr() }
func (c *hostConn) Post(string, []byte) (*http.Response, error)            { return c.respOrErr() }
func (c *hostConn) PostFromRelated(string, []byte) (*http.Response, error) { return c.respOrErr() }
func (c *hostConn) Patch(string, []byte) (*http.Response, error)           { return c.respOrErr() }
func (c *hostConn) Delete(string, []byte) (*http.Response, error)          { return c.respOrErr() }
func (c *hostConn) respOrErr() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.resp(), nil
}

func ioRead(s string) *strings.Reader { return strings.NewReader(s) }

func TestHostMethods(t *testing.T) {
	body := `{"count":1,"id":7,"name":"h","results":[{"id":7,"name":"h"}]}`
	c := &hostConn{body: body}
	h := NewHost(c)
	if h.URI != "hosts/" || h.DataConversion == nil {
		t.Fatal("constructor")
	}
	if got, e := h.GetAllHosts(); e != nil || got.Count != 1 {
		t.Fatal(got, e)
	}
	if got, e := h.GetHost("h"); e != nil || got.Results[0].ID != 7 {
		t.Fatal(got, e)
	}
	if id, e := h.GetHostID("h"); e != nil || id != 7 {
		t.Fatal(id, e)
	}
	if code, e := h.DeleteHost(7); e != nil || code != 200 {
		t.Fatal(code, e)
	}
	if got, e := h.UpdateHost(7, HostRequestSchema{Name: "x"}); e != nil || got.Name != "h" {
		t.Fatal(got, e)
	}
	c.err = errors.New("fail")
	if _, e := h.GetAllHosts(); e == nil {
		t.Fatal("expected")
	}
	if _, e := h.GetHost("h"); e == nil {
		t.Fatal("expected")
	}
	if _, e := h.GetHostID("h"); e == nil {
		t.Fatal("expected")
	}
	if _, e := h.DeleteHost(1); e == nil {
		t.Fatal("expected")
	}
	if _, e := h.UpdateHost(1, HostRequestSchema{}); e == nil {
		t.Fatal("expected")
	}
	c.err = nil
	c.body = "{"
	if _, e := h.GetAllHosts(); e == nil {
		t.Fatal("decode")
	}
	if _, e := h.GetHost("x"); e == nil {
		t.Fatal("decode")
	}
	if _, e := h.UpdateHost(1, HostRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
	for _, b := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`} {
		c.body = b
		_, e := h.GetHostID("x")
		if e == nil {
			t.Fatal("lookup")
		}
	}
}
