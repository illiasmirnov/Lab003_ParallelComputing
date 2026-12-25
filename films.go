// Package filmfile зберігає структуровані дані про фільми у CSV.
package filmfile

import (
	"Lab003_ParallelComputing/numfile"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Film struct {
	Title, Director, Country string
	Profitable               bool
}

func Write(path string, films []Film) error {
	return numfile.Recover(func() error {
		f, e := os.Create(path)
		if e != nil {
			return e
		}
		defer f.Close()
		w := csv.NewWriter(f)
		if e = w.Write([]string{"Назва", "Режисер", "Країна", "Прибутковий"}); e != nil {
			return e
		}
		for _, v := range films {
			if e = w.Write([]string{v.Title, v.Director, v.Country, strconv.FormatBool(v.Profitable)}); e != nil {
				return e
			}
		}
		w.Flush()
		return w.Error()
	})
}
func Read(path string) (films []Film, err error) {
	err = numfile.Recover(func() error {
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.FieldsPerRecord = 4
		rows, e := r.ReadAll()
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return errors.New("файл порожній")
		}
		if rows[0][0] != "Назва" || rows[0][1] != "Режисер" || rows[0][2] != "Країна" || rows[0][3] != "Прибутковий" {
			return errors.New("невірний заголовок CSV")
		}
		for i, row := range rows[1:] {
			b, e := strconv.ParseBool(row[3])
			if e != nil {
				return fmt.Errorf("рядок %d: %w", i+2, e)
			}
			films = append(films, Film{row[0], row[1], row[2], b})
		}
		return nil
	})
	return
}
func Delete(films []Film, n, k int) ([]Film, error) {
	if n < 1 || n > len(films)+1 || k < 0 || k > len(films)-(n-1) {
		return nil, errors.New("некоректні N або K")
	}
	return append(append([]Film{}, films[:n-1]...), films[n-1+k:]...), nil
}
func Insert(films []Film, k int, film Film) ([]Film, error) {
	if k < 1 || k > len(films)+1 {
		return nil, errors.New("некоректний номер вставки")
	}
	r := append([]Film{}, films[:k-1]...)
	r = append(r, film)
	return append(r, films[k-1:]...), nil
}
