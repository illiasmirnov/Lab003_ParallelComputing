package main

import (
	"Lab003_ParallelComputing/filmfile"
	"Lab003_ParallelComputing/numfile"
	"Lab003_ParallelComputing/roots"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Input struct {
	Numbers                   []int
	Films                     []filmfile.Film
	DeleteN, DeleteK, InsertK int
	NewFilm                   filmfile.Film
}

func showFilms(f []filmfile.Film) {
	for i, v := range f {
		fmt.Printf("%d. %s | %s | %s | прибутковий: %t\n", i+1, v.Title, v.Director, v.Country, v.Profitable)
	}
}
func run(in Input, out string) error {
	if e := os.MkdirAll(out, 0755); e != nil {
		return e
	}
	fmt.Println("Лабораторна робота №3 — варіант 19")
	fmt.Println("\n1. Числовий файл")
	path := filepath.Join(out, "numbers.txt")
	if e := numfile.WriteRoots(path, in.Numbers); e != nil {
		return e
	}
	v, e := numfile.Read(path)
	if e != nil {
		return e
	}
	fmt.Println("Квадратні корені:", v)
	s, e := numfile.MinMaxSum(v)
	if e != nil {
		return e
	}
	fmt.Printf("Сума найбільшого і найменшого: %.8f\n", s)
	fmt.Println("Демонстрація recover:", numfile.Recover(func() error { panic("тестова паніка") }))
	fmt.Println("\n2. Текстовий файл")
	p := filepath.Join(out, "films.csv")
	if e = filmfile.Write(p, in.Films); e != nil {
		return e
	}
	f, e := filmfile.Read(p)
	if e != nil {
		return e
	}
	fmt.Println("Початковий файл:")
	showFilms(f)
	f, e = filmfile.Delete(f, in.DeleteN, in.DeleteK)
	if e != nil {
		return e
	}
	f, e = filmfile.Insert(f, in.InsertK, in.NewFilm)
	if e != nil {
		return e
	}
	p = filepath.Join(out, "films_updated.csv")
	if e = filmfile.Write(p, f); e != nil {
		return e
	}
	f, e = filmfile.Read(p)
	if e != nil {
		return e
	}
	fmt.Println("Змінений файл:")
	showFilms(f)
	fmt.Println("\n3. Паралельні чисельні методи")
	intervals, e := roots.Scan(-6, 4, 0.1)
	if e != nil {
		return e
	}
	var b strings.Builder
	fmt.Fprintln(&b, "5*sin(x)-cos(x)=0; [-6;4]; epsilon=1e-5; крок сканування=0.1")
	fmt.Fprintln(&b, "Інтервал | Метод | Корінь | Ітерації | |f(x)| | Абсолютна похибка")
	failed := false
	for _, r := range roots.Parallel(intervals) {
		if r.Err != nil {
			failed = true
			fmt.Fprintf(&b, "[%.2f;%.2f] | %s | %v\n", r.Interval.A, r.Interval.B, r.Method, r.Err)
			continue
		}
		fmt.Fprintf(&b, "[%.2f;%.2f] | %s | %.10f | %d | %.3e | %.3e\n", r.Interval.A, r.Interval.B, r.Method, r.X, r.Iterations, r.Residual, r.ExactError)
	}
	fmt.Fprintln(&b, "Точний розв'язок: x=atan(1/5)+k*pi; у межах [-6;4].")
	fmt.Print(b.String())
	if e = os.WriteFile(filepath.Join(out, "roots.txt"), []byte(b.String()), 0644); e != nil {
		return e
	}
	if failed {
		return fmt.Errorf("один із методів не збігся")
	}
	return nil
}
func main() {
	path := "input.json"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	out := "output"
	if len(os.Args) > 2 {
		out = os.Args[2]
	}
	data, e := os.ReadFile(path)
	var in Input
	if e == nil {
		e = json.Unmarshal(data, &in)
	}
	if e == nil {
		e = run(in, out)
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, "Помилка:", e)
		os.Exit(1)
	}
}
