package roots

import (
	"testing"
)

func TestParallel(t *testing.T) {
	iv, e := Scan(-6, 4, .1)
	if e != nil || len(iv) != 3 {
		t.Fatal(iv, e)
	}
	r := Parallel(iv)
	if len(r) != 6 {
		t.Fatal(r)
	}
	for _, v := range r {
		if v.Err != nil || v.ExactError > Eps || v.Residual > Eps {
			t.Fatal(v)
		}
	}
}
