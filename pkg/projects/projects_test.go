package projects

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type projectConn struct {
	body    string
	err     error
	postErr error
}

func (c *projectConn) r() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
func (c *projectConn) Get(string, map[string]string) (*http.Response, error) { return c.r() }
func (c *projectConn) GetFromRelated(string) (*http.Response, error)         { return c.r() }
func (c *projectConn) Post(string, []byte) (*http.Response, error)           { return c.r() }
func (c *projectConn) PostFromRelated(string, []byte) (*http.Response, error) {
	if c.postErr != nil {
		return nil, c.postErr
	}
	return c.r()
}
func (c *projectConn) Patch(string, []byte) (*http.Response, error)  { return c.r() }
func (c *projectConn) Delete(string, []byte) (*http.Response, error) { return c.r() }
func TestProjectMethods(t *testing.T) {
	c := &projectConn{body: `{"count":1,"results":[{"id":3,"name":"p","related":{"update":"/update/"}}]}`}
	p := NewProject(c)
	if x, e := p.GetAllProjects(); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := p.GetProject("p"); e != nil || x.Results[0].ID != 3 {
		t.Fatal(x, e)
	}
	if id, e := p.GetProjectID("p"); e != nil || id != 3 {
		t.Fatal(id, e)
	}
	if _, e := p.SyncProject("p"); e != nil {
		t.Fatal(e)
	}
	c.err = errors.New("fail")
	if _, e := p.GetAllProjects(); e == nil {
		t.Fatal()
	}
	if _, e := p.GetProject("x"); e == nil {
		t.Fatal()
	}
	if _, e := p.GetProjectID("x"); e == nil {
		t.Fatal()
	}
	if _, e := p.SyncProject("x"); e == nil {
		t.Fatal()
	}
	c.err = nil
	for _, b := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`, `{`} {
		c.body = b
		if _, e := p.GetProjectID("x"); e == nil {
			t.Fatal()
		}
	}
	c.body = `{`
	if _, e := p.GetAllProjects(); e == nil {
		t.Fatal("decode")
	}
	c.body = `{"results":[{"id":1,"related":{"update":"u"}}]}`
	c.postErr = errors.New("sync failed")
	if _, e := p.SyncProject("p"); e == nil {
		t.Fatal("sync error")
	}

	c.postErr = nil
	for _, body := range []string{
		`{"results":[]}`,
		`{"results":[{"id":1},{"id":2}]}`,
		`{"results":[{"id":1,"related":{}}]}`,
	} {
		c.body = body
		if _, e := p.SyncProject("p"); e == nil {
			t.Fatalf("expected sync validation error for %s", body)
		}
	}
}
