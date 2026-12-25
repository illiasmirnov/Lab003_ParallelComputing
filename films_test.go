package filmfile

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestFilms(t *testing.T) {
	f := []Film{{"A", "d", "UA", true}, {"B", "d", "UA", false}, {"C", "d", "UA", true}}
	p := filepath.Join(t.TempDir(), "films.csv")
	if e := Write(p, f); e != nil {
		t.Fatal(e)
	}
	r, e := Read(p)
	if e != nil || !reflect.DeepEqual(r, f) {
		t.Fatal(r, e)
	}
	r, e = Delete(r, 2, 1)
	if e != nil || len(r) != 2 {
		t.Fatal(r, e)
	}
	r, e = Insert(r, 2, f[1])
	if e != nil || !reflect.DeepEqual(r, f) {
		t.Fatal(r, e)
	}
}
