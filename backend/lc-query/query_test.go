package query

import (
	"testing"
	"testing/fstest"
)

func TestRegistry(t *testing.T) {
	r, e := Load(fstest.MapFS{"sql/users/get.sql": {Data: []byte("SELECT id FROM users WHERE id=$1")}}, "sql")
	if e != nil {
		t.Fatal(e)
	}
	s, e := r.SQL("users.get")
	if e != nil || s != "SELECT id FROM users WHERE id=$1" {
		t.Fatal(s, e)
	}
	if _, e = r.SQL("bad"); e == nil {
		t.Fatal("expected error")
	}
}
