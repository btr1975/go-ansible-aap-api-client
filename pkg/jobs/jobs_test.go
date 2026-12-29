package jobs

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failure") }
func (failingReader) Close() error             { return nil }

type jobConn struct {
	body string
	err  error
}

func (c *jobConn) r() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
func (c *jobConn) Get(string, map[string]string) (*http.Response, error)  { return c.r() }
func (c *jobConn) GetFromRelated(string) (*http.Response, error)          { return c.r() }
func (c *jobConn) Post(string, []byte) (*http.Response, error)            { return c.r() }
func (c *jobConn) PostFromRelated(string, []byte) (*http.Response, error) { return c.r() }
func (c *jobConn) Patch(string, []byte) (*http.Response, error)           { return c.r() }
func (c *jobConn) Delete(string, []byte) (*http.Response, error)          { return c.r() }

type jobConnReadError struct{}

func (*jobConnReadError) Get(string, map[string]string) (*http.Response, error) {
	return &http.Response{Body: failingReader{}}, nil
}
func (*jobConnReadError) GetFromRelated(string) (*http.Response, error)          { return nil, nil }
func (*jobConnReadError) Post(string, []byte) (*http.Response, error)            { return nil, nil }
func (*jobConnReadError) PostFromRelated(string, []byte) (*http.Response, error) { return nil, nil }
func (*jobConnReadError) Patch(string, []byte) (*http.Response, error)           { return nil, nil }
func (*jobConnReadError) Delete(string, []byte) (*http.Response, error)          { return nil, nil }

func TestJobMethods(t *testing.T) {
	c := &jobConn{body: `{"count":1,"results":[{"id":9,"status":"successful"}],"id":9,"status":"successful"}`}
	j := NewJob(c)
	if x, e := j.GetAllJobs(); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := j.GetJob(9); e != nil || x.ID != 9 {
		t.Fatal(x, e)
	}
	if s, e := j.GetJobStdOut(9, "txt"); e != nil || s == "" {
		t.Fatal(s, e)
	}
	if s, e := j.GetJobStatus(9); e != nil || s != "successful" {
		t.Fatal(s, e)
	}
	c.body = `{"status":""}`
	if _, e := j.GetJobStatus(1); e == nil {
		t.Fatal()
	}
	c.body = `{`
	if _, e := j.GetAllJobs(); e == nil {
		t.Fatal("decode")
	}
	if _, e := j.GetJob(1); e == nil {
		t.Fatal("decode")
	}
	j.connection = &jobConnReadError{}
	if _, e := j.GetJobStdOut(1, "txt"); e == nil {
		t.Fatal("stdout read error")
	}
	j.connection = c
	c.err = errors.New("fail")
	for _, f := range []func() error{func() error { _, e := j.GetAllJobs(); return e }, func() error { _, e := j.GetJob(1); return e }, func() error { _, e := j.GetJobStdOut(1, "txt"); return e }, func() error { _, e := j.GetJobStatus(1); return e }} {
		if f() == nil {
			t.Fatal()
		}

	}
}
