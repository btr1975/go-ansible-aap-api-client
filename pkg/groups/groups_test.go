package groups

import (
	"errors"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/hosts"
	"io"
	"net/http"
	"strings"
	"testing"
)

type groupConn struct {
	body    string
	err     error
	methods []string
}

func (c *groupConn) r() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &http.Response{StatusCode: 201, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
func (c *groupConn) Get(string, map[string]string) (*http.Response, error) {
	c.methods = append(c.methods, "get")
	return c.r()
}
func (c *groupConn) GetFromRelated(string) (*http.Response, error) { return c.r() }
func (c *groupConn) Post(string, []byte) (*http.Response, error) {
	c.methods = append(c.methods, "post")
	return c.r()
}
func (c *groupConn) PostFromRelated(string, []byte) (*http.Response, error) { return c.r() }
func (c *groupConn) Patch(string, []byte) (*http.Response, error) {
	c.methods = append(c.methods, "patch")
	return c.r()
}
func (c *groupConn) Delete(string, []byte) (*http.Response, error) {
	c.methods = append(c.methods, "delete")
	return c.r()
}

func TestGroupMethods(t *testing.T) {
	c := &groupConn{body: `{"count":1,"id":4,"name":"g","results":[{"id":4,"name":"g"}]}`}
	g := NewGroup(c)
	if g.URI != "groups/" {
		t.Fatal()
	}
	if x, e := g.GetAllGroups(); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := g.GetGroup("g"); e != nil || x.Results[0].ID != 4 {
		t.Fatal(x, e)
	}
	if id, e := g.GetGroupID("g"); e != nil || id != 4 {
		t.Fatal(id, e)
	}
	if code, e := g.DeleteGroup(4); e != nil || code != 201 {
		t.Fatal(code, e)
	}
	if x, e := g.UpdateGroup(4, GroupRequestSchema{Name: "g"}); e != nil || x.Name != "g" {
		t.Fatal(x, e)
	}
	if r, e := g.AddHostToGroup(4, hosts.HostRequestSchema{Name: "h"}); e != nil || r.StatusCode != 201 {
		t.Fatal(e)
	}
	c.err = errors.New("fail")
	if _, e := g.GetAllGroups(); e == nil {
		t.Fatal()
	}
	if _, e := g.GetGroup("x"); e == nil {
		t.Fatal()
	}
	if _, e := g.GetGroupID("x"); e == nil {
		t.Fatal()
	}
	if _, e := g.DeleteGroup(1); e == nil {
		t.Fatal()
	}
	if _, e := g.UpdateGroup(1, GroupRequestSchema{}); e == nil {
		t.Fatal()
	}
	if _, e := g.AddHostToGroup(1, hosts.HostRequestSchema{}); e == nil {
		t.Fatal()
	}
	c.err = nil
	for _, b := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`, `{`} {
		c.body = b
		if _, e := g.GetGroupID("x"); e == nil {
			t.Fatal()
		}
	}
	c.body = `{`
	if _, e := g.GetAllGroups(); e == nil {
		t.Fatal("decode")
	}
	if _, e := g.UpdateGroup(1, GroupRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
}
