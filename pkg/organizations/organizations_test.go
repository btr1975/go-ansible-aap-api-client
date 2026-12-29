package organizations

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type orgConn struct {
	body        string
	relatedBody string
	err         error
}

func (c *orgConn) r() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
func (c *orgConn) Get(string, map[string]string) (*http.Response, error) { return c.r() }
func (c *orgConn) GetFromRelated(string) (*http.Response, error) {
	if c.relatedBody != "" {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.relatedBody))}, nil
	}
	return c.r()
}
func (c *orgConn) Post(string, []byte) (*http.Response, error)            { return c.r() }
func (c *orgConn) PostFromRelated(string, []byte) (*http.Response, error) { return c.r() }
func (c *orgConn) Patch(string, []byte) (*http.Response, error)           { return c.r() }
func (c *orgConn) Delete(string, []byte) (*http.Response, error)          { return c.r() }
func TestOrganizationMethods(t *testing.T) {
	c := &orgConn{body: `{"count":1,"id":2,"name":"o","results":[{"id":2,"name":"o","related":{"projects":"p","inventories":"i","job_templates":"j"}}]}`}
	o := NewOrganization(c)
	if x, e := o.GetAllOrganizations(); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := o.GetOrganization("o"); e != nil || x.Results[0].ID != 2 {
		t.Fatal(x, e)
	}
	if id, e := o.GetOrganizationID("o"); e != nil || id != 2 {
		t.Fatal(id, e)
	}
	if x, e := o.GetOrganizationProjects("o"); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := o.GetOrganizationInventories("o"); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := o.GetOrganizationJobTemplates("o"); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if code, e := o.DeleteOrganization(2); e != nil || code != 200 {
		t.Fatal(code, e)
	}
	if x, e := o.UpdateOrganization(2, OrganizationRequestSchema{Name: "o"}); e != nil || x.Name != "o" {
		t.Fatal(x, e)
	}
	if x, e := o.CreateOrganization(OrganizationRequestSchema{Name: "o"}); e != nil || x.Name != "o" {
		t.Fatal(x, e)
	}
	c.err = errors.New("fail")
	if _, e := o.GetAllOrganizations(); e == nil {
		t.Fatal()
	}
	if _, e := o.GetOrganization("x"); e == nil {
		t.Fatal()
	}
	if _, e := o.GetOrganizationID("x"); e == nil {
		t.Fatal()
	}
	if _, e := o.GetOrganizationProjects("x"); e == nil {
		t.Fatal()
	}
	if _, e := o.GetOrganizationInventories("x"); e == nil {
		t.Fatal()
	}
	if _, e := o.GetOrganizationJobTemplates("x"); e == nil {
		t.Fatal()
	}
	if _, e := o.DeleteOrganization(1); e == nil {
		t.Fatal()
	}
	if _, e := o.UpdateOrganization(1, OrganizationRequestSchema{}); e == nil {
		t.Fatal()
	}
	if _, e := o.CreateOrganization(OrganizationRequestSchema{}); e == nil {
		t.Fatal()
	}
	c.err = nil
	for _, b := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`, `{`} {
		c.body = b
		if _, e := o.GetOrganizationID("x"); e == nil {
			t.Fatal()
		}
	}
	c.body = `{`
	if _, e := o.GetAllOrganizations(); e == nil {
		t.Fatal("decode")
	}
	if _, e := o.UpdateOrganization(1, OrganizationRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
	if _, e := o.CreateOrganization(OrganizationRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
	c.body = `{"results":[{"id":1,"related":{"projects":"p","inventories":"i","job_templates":"j"}}]}`
	c.relatedBody = `{`
	for _, call := range []func() error{
		func() error { _, e := o.GetOrganizationProjects("x"); return e },
		func() error { _, e := o.GetOrganizationInventories("x"); return e },
		func() error { _, e := o.GetOrganizationJobTemplates("x"); return e },
	} {
		if call() == nil {
			t.Fatal("related decode")
		}
	}
	c.relatedBody = ""
	for _, body := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`} {
		c.body = body
		if _, e := o.GetOrganizationProjects("x"); e == nil {
			t.Fatal("lookup")
		}
		if _, e := o.GetOrganizationInventories("x"); e == nil {
			t.Fatal("lookup")
		}
		if _, e := o.GetOrganizationJobTemplates("x"); e == nil {
			t.Fatal("lookup")
		}
	}
}
