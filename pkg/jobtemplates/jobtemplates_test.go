package jobtemplates

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type jtConn struct {
	body string
	err  error
}

func (c *jtConn) r() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
func (c *jtConn) Get(string, map[string]string) (*http.Response, error)  { return c.r() }
func (c *jtConn) GetFromRelated(string) (*http.Response, error)          { return c.r() }
func (c *jtConn) Post(string, []byte) (*http.Response, error)            { return c.r() }
func (c *jtConn) PostFromRelated(string, []byte) (*http.Response, error) { return c.r() }
func (c *jtConn) Patch(string, []byte) (*http.Response, error)           { return c.r() }
func (c *jtConn) Delete(string, []byte) (*http.Response, error)          { return c.r() }
func TestJobTemplateMethods(t *testing.T) {
	c := &jtConn{body: `{"count":1,"results":[{"id":8,"name":"jt"}],"id":8}`}
	j := NewJobTemplate(c)
	if x, e := j.GetAllJobTemplates(); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := j.GetJobTemplate("jt"); e != nil || x.Results[0].ID != 8 {
		t.Fatal(x, e)
	}
	if id, e := j.GetJobTemplateID("jt"); e != nil || id != 8 {
		t.Fatal(id, e)
	}
	if x, e := j.LaunchJobTemplate(8, JobTemplateSimpleRequestSchema{}); e != nil || x.ID != 8 {
		t.Fatal(x, e)
	}
	c.err = errors.New("fail")
	for _, f := range []func() error{func() error { _, e := j.GetAllJobTemplates(); return e }, func() error { _, e := j.GetJobTemplate("x"); return e }, func() error { _, e := j.GetJobTemplateID("x"); return e }, func() error { _, e := j.LaunchJobTemplate(1, make(chan int)); return e }} {
		if f() == nil {
			t.Fatal()
		}
	}
	c.err = nil
	for _, b := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`, `{`} {
		c.body = b
		if _, e := j.GetJobTemplateID("x"); e == nil {
			t.Fatal()
		}
	}
	c.body = `{`
	if _, e := j.GetAllJobTemplates(); e == nil {
		t.Fatal("decode")
	}
	if _, e := j.LaunchJobTemplate(1, JobTemplateSimpleRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
}

func TestJobManagement(t *testing.T) {
	c := &jtConn{body: `{"results":[{"id":2,"name":"jt"}],"id":3,"status":"successful"}`}
	m, e := NewJobManagement(c, "jt", "inv")
	if e != nil {
		t.Fatal(e)
	}
	if e = m.Run(JobTemplateSimpleRequestSchema{}); e != nil {
		t.Fatal(e)
	}
	// A pre-launched terminal job exercises polling without launching again.
	r, e := m.PollCompletion(true, JobTemplateSimpleRequestSchema{})
	if e != nil || r.JobID != 3 || r.Status != "successful" {
		t.Fatal(r, e)
	}
	c.err = errors.New("fail")
	if _, e := NewJobManagement(c, "jt", "inv"); e == nil {
		t.Fatal()
	}
	c.err = nil
	c.body = `{"results":[{"id":2,"name":"jt"}],"id":3}`
	m2, e := NewJobManagement(c, "jt", "inv")
	if e != nil {
		t.Fatal(e)
	}
	c.err = errors.New("launch")
	if _, e := m2.PollCompletion(false, JobTemplateSimpleRequestSchema{}); e == nil {
		t.Fatal("launch error")
	}
	c.err = nil
	m2.jobID = 3
	c.err = errors.New("status")
	if _, e := m2.PollCompletion(false, JobTemplateSimpleRequestSchema{}); e == nil {
		t.Fatal("status error")
	}
}
