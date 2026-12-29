package inventories

import (
	"errors"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/groups"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/hosts"
	"io"
	"net/http"
	"strings"
	"testing"
)

type invConn struct {
	body       string
	err        error
	n          int
	failPostAt int
}

func (c *invConn) r() (*http.Response, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
func (c *invConn) Get(string, map[string]string) (*http.Response, error) { return c.r() }
func (c *invConn) GetFromRelated(string) (*http.Response, error)         { return c.r() }
func (c *invConn) Post(string, []byte) (*http.Response, error) {
	c.n++
	if c.failPostAt > 0 && c.n == c.failPostAt {
		return nil, errors.New("post failure")
	}
	return c.r()
}
func (c *invConn) PostFromRelated(string, []byte) (*http.Response, error) { return c.r() }
func (c *invConn) Patch(string, []byte) (*http.Response, error)           { return c.r() }
func (c *invConn) Delete(string, []byte) (*http.Response, error)          { return c.r() }
func TestInventoryMethods(t *testing.T) {
	c := &invConn{body: `{"count":1,"results":[{"id":5,"name":"i"}],"id":5,"name":"i"}`}
	i := NewInventory(c)
	if x, e := i.GetAllInventories(); e != nil || x.Count != 1 {
		t.Fatal(x, e)
	}
	if x, e := i.GetInventory("i"); e != nil || x.Results[0].ID != 5 {
		t.Fatal(x, e)
	}
	if id, e := i.GetInventoryID("i"); e != nil || id != 5 {
		t.Fatal(id, e)
	}
	if code, e := i.DeleteInventory(5); e != nil || code != 200 {
		t.Fatal(code, e)
	}
	if x, e := i.UpdateInventory(5, InventoryRequestSchema{Name: "i"}); e != nil || x.ID != 5 {
		t.Fatal(x, e)
	}
	if x, e := i.CreateInventory(InventoryRequestSchema{Name: "i"}); e != nil || x.ID != 5 {
		t.Fatal(x, e)
	}
	if x, e := i.AddHostToInventory(5, hosts.HostRequestSchema{Name: "h"}); e != nil || x.ID != 5 {
		t.Fatal(x, e)
	}
	if x, e := i.AddGroupToInventory(5, groups.GroupRequestSchema{Name: "g"}); e != nil || x.ID != 5 {
		t.Fatal(x, e)
	}
	c.err = errors.New("fail")
	for _, f := range []func() error{func() error { _, e := i.GetAllInventories(); return e }, func() error { _, e := i.GetInventory("x"); return e }, func() error { _, e := i.GetInventoryID("x"); return e }, func() error { _, e := i.DeleteInventory(1); return e }, func() error { _, e := i.UpdateInventory(1, InventoryRequestSchema{}); return e }, func() error { _, e := i.CreateInventory(InventoryRequestSchema{}); return e }, func() error { _, e := i.AddHostToInventory(1, hosts.HostRequestSchema{}); return e }, func() error { _, e := i.AddGroupToInventory(1, groups.GroupRequestSchema{}); return e }} {
		if f() == nil {
			t.Fatal()
		}
	}
	c.err = nil
	for _, b := range []string{`{"results":[]}`, `{"results":[{"id":1},{"id":2}]}`, `{`} {
		c.body = b
		if _, e := i.GetInventoryID("x"); e == nil {
			t.Fatal()
		}
	}
	c.body = `{`
	if _, e := i.GetAllInventories(); e == nil {
		t.Fatal("decode")
	}
	if _, e := i.UpdateInventory(1, InventoryRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
	if _, e := i.CreateInventory(InventoryRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
	if _, e := i.AddHostToInventory(1, hosts.HostRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
	if _, e := i.AddGroupToInventory(1, groups.GroupRequestSchema{}); e == nil {
		t.Fatal("decode")
	}
}

func TestInventoryBuilder(t *testing.T) {
	c := &invConn{body: `{"id":1,"name":"custom","results":[{"id":1,"name":"i"}]}`}
	m := NewInventoryManagement(c)
	b := NewInventoryBuilder(m, InventoryRequestSchema{Name: "net"})
	b.AddIOSHost(hosts.HostRequestSchema{Name: "a"})
	b.AddIOSHosts([]hosts.HostRequestSchema{{Name: "b"}})
	b.AddIOSXRHost(hosts.HostRequestSchema{Name: "c"})
	b.AddIOSXRHosts([]hosts.HostRequestSchema{{Name: "d"}})
	b.AddNXOSHost(hosts.HostRequestSchema{Name: "e"})
	b.AddNXOSHosts([]hosts.HostRequestSchema{{Name: "f"}})
	b.AddEOSHost(hosts.HostRequestSchema{Name: "g"})
	b.AddEOSHosts([]hosts.HostRequestSchema{{Name: "h"}})
	if e := b.AddCustomGroup(groups.GroupRequestSchema{Name: "custom"}); e != nil {
		t.Fatal(e)
	}
	if e := b.AddCustomGroups([]groups.GroupRequestSchema{{Name: "other"}}); e != nil {
		t.Fatal(e)
	}
	if e := b.AddCustomGroup(groups.GroupRequestSchema{Name: "custom"}); e == nil {
		t.Fatal()
	}
	if e := b.AddCustomGroups([]groups.GroupRequestSchema{{Name: "x"}, {Name: "custom"}}); e == nil {
		t.Fatal()
	}
	if e := b.AddHostToCustomGroup("missing", hosts.HostRequestSchema{}); e == nil {
		t.Fatal()
	}
	if e := b.AddHostToCustomGroup("custom", hosts.HostRequestSchema{Name: "z"}); e != nil {
		t.Fatal(e)
	}
	if e := b.AddHostsToCustomGroup("custom", []hosts.HostRequestSchema{{Name: "y"}}); e != nil {
		t.Fatal(e)
	}
	if e := b.AddHostsToCustomGroup("missing", nil); e == nil {
		t.Fatal("missing group")
	}
	if _, e := b.getBasicGroupsRequestSchema("bad"); e == nil {
		t.Fatal()
	}
	if e := b.Run(); e != nil {
		t.Fatal(e)
	}
}

func TestInventoryBuilderRunErrors(t *testing.T) {
	for _, failAt := range []int{1, 2, 6} {
		c := &invConn{
			body:       `{"id":1,"name":"custom","results":[{"id":1,"name":"i"}]}`,
			failPostAt: failAt,
		}
		b := NewInventoryBuilder(NewInventoryManagement(c), InventoryRequestSchema{Name: "net"})
		if failAt == 6 {
			b.AddIOSHost(hosts.HostRequestSchema{Name: "host"})
		}
		if err := b.Run(); err == nil {
			t.Fatalf("failAt=%d: expected error", failAt)
		}
	}
}
