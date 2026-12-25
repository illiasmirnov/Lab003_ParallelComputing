// Package roots локалізує корені та уточнює їх паралельно.
package roots

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
)

const Eps = 1e-5

type Interval struct{ A, B float64 }
type Result struct {
	Interval                Interval
	Method                  string
	X, Residual, ExactError float64
	Iterations              int
	Err                     error
}

func F(x float64) float64          { return 5*math.Sin(x) - math.Cos(x) }
func derivative(x float64) float64 { return 5*math.Cos(x) + math.Sin(x) }
func Scan(a, b, h float64) ([]Interval, error) {
	if !(a < b && h > 0) || math.IsInf(a, 0) || math.IsInf(b, 0) || math.IsInf(h, 0) || math.IsNaN(h) || (b-a)/h > 1e6 {
		return nil, errors.New("некоректний інтервал чи крок")
	}
	var intervals []Interval
	for x := a; x < b; {
		y := math.Min(x+h, b)
		if y == x {
			return nil, errors.New("занадто малий крок")
		}
		if F(x) == 0 {
			intervals = append(intervals, Interval{x, x})
		} else if F(x)*F(y) < 0 {
			intervals = append(intervals, Interval{x, y})
		}
		x = y
	}
	if F(b) == 0 {
		intervals = append(intervals, Interval{b, b})
	}
	return intervals, nil
}
func exact(x float64) float64 {
	base := math.Atan(0.2)
	return base + math.Round((x-base)/math.Pi)*math.Pi
}
func finish(iv Interval, method string, x float64, i int) Result {
	return Result{iv, method, x, math.Abs(F(x)), math.Abs(x - exact(x)), i, nil}
}
func failure(iv Interval, method string, e error) Result {
	return Result{Interval: iv, Method: method, Err: e}
}
func iterate(iv Interval) (r Result) {
	const name = "Ітерацій"
	defer func() {
		if p := recover(); p != nil {
			r = failure(iv, name, fmt.Errorf("panic: %v", p))
		}
	}()
	if iv.A == iv.B {
		return finish(iv, name, iv.A, 0)
	}
	x := (iv.A + iv.B) / 2
	// x(k+1)=x(k)-lambda*f(x(k)), знак lambda залежить від похідної.
	lambda := 1 / math.Copysign(math.Sqrt(26), derivative(x))
	// Для коротких відрізків локалізації похідна монотонного f не змінює знак.
	for i := 1; i <= 1000; i++ {
		next := x - lambda*F(x)
		if math.IsNaN(next) || math.IsInf(next, 0) || next < iv.A-Eps || next > iv.B+Eps {
			return failure(iv, name, errors.New("ітерації вийшли за межі"))
		}
		if math.Abs(next-x) <= Eps && math.Abs(F(next)) <= Eps {
			return finish(iv, name, next, i)
		}
		x = next
	}
	return failure(iv, name, errors.New("перевищено ліміт ітерацій"))
}
func secant(iv Interval) (r Result) {
	const name = "Посічених"
	defer func() {
		if p := recover(); p != nil {
			r = failure(iv, name, fmt.Errorf("panic: %v", p))
		}
	}()
	if iv.A == iv.B {
		return finish(iv, name, iv.A, 0)
	}
	x0, x1 := iv.A, iv.B
	for i := 1; i <= 1000; i++ {
		f0, f1 := F(x0), F(x1)
		if math.Abs(f1) <= Eps {
			return finish(iv, name, x1, i-1)
		}
		den := f1 - f0
		if math.Abs(den) < 1e-15 {
			return failure(iv, name, errors.New("нульовий знаменник"))
		}
		next := x1 - f1*(x1-x0)/den
		if math.IsNaN(next) || math.IsInf(next, 0) {
			return failure(iv, name, errors.New("нечисловий результат"))
		}
		if math.Abs(next-x1) <= Eps && math.Abs(F(next)) <= Eps {
			return finish(iv, name, next, i)
		}
		x0, x1 = x1, next
	}
	return failure(iv, name, errors.New("перевищено ліміт ітерацій"))
}
func Parallel(intervals []Interval) []Result {
	ch := make(chan Result)
	var wg sync.WaitGroup
	for _, iv := range intervals {
		for _, method := range []func(Interval) Result{iterate, secant} {
			wg.Add(1)
			go func(iv Interval, method func(Interval) Result) { defer wg.Done(); ch <- method(iv) }(iv, method)
		}
	}
	go func() { wg.Wait(); close(ch) }()
	var results []Result
	for r := range ch {
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Interval.A == results[j].Interval.A {
			return results[i].Method < results[j].Method
		}
		return results[i].Interval.A < results[j].Interval.A
	})
	return results
}
