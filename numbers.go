// Package numfile працює з файлами числових даних.
package numfile

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
)

func Recover(fn func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("відновлення після паніки: %v", p)
		}
	}()
	return fn()
}
func WriteRoots(path string, nums []int) error {
	return Recover(func() error {
		if len(nums) == 0 {
			return errors.New("порожня послідовність")
		}
		for _, n := range nums {
			if n < 0 {
				return fmt.Errorf("квадратний корінь від'ємного числа %d", n)
			}
		}
		f, e := os.Create(path)
		if e != nil {
			return e
		}
		defer f.Close()
		w := bufio.NewWriter(f)
		for _, n := range nums {
			if _, e = fmt.Fprintf(w, "%.17g\n", math.Sqrt(float64(n))); e != nil {
				return e
			}
		}
		return w.Flush()
	})
}
func Read(path string) (values []float64, err error) {
	err = Recover(func() error {
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			v, e := strconv.ParseFloat(s.Text(), 64)
			if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("некоректне число: %q", s.Text())
			}
			values = append(values, v)
		}
		if e = s.Err(); e != nil {
			return e
		}
		if len(values) == 0 {
			return errors.New("файл порожній")
		}
		return nil
	})
	return
}
func MinMaxSum(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, errors.New("немає чисел")
	}
	lo, hi := values[0], values[0]
	for _, v := range values {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return lo + hi, nil
}
