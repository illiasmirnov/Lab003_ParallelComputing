package numfile

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "n.txt")
	if e := WriteRoots(p, []int{1, 4, 9}); e != nil {
		t.Fatal(e)
	}
	r, e := Read(p)
	if e != nil || !reflect.DeepEqual(r, []float64{1, 2, 3}) {
		t.Fatal(r, e)
	}
	s, e := MinMaxSum(r)
	if s != 4 || e != nil {
		t.Fatal(s, e)
	}
	if e := WriteRoots(p, []int{-1}); e == nil {
		t.Fatal("negative")
	}
	if e := Recover(func() error { panic("test") }); e == nil {
		t.Fatal("recover")
	}
}
