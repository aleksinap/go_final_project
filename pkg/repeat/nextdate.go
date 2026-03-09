package repeat

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

func afterNow(d, now time.Time) bool {
	d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return d.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("empty repeat")
	}

	start, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")

	switch parts[0] {

	case "d":
		if len(parts) != 2 {
			return "", errors.New("bad d format")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > 400 {
			return "", errors.New("bad d value")
		}
		d := start
		for {
			d = d.AddDate(0, 0, n)
			if afterNow(d, now) {
				return d.Format("20060102"), nil
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("bad y format")
		}
		d := start
		for {
			d = d.AddDate(1, 0, 0)
			if afterNow(d, now) {
				return d.Format("20060102"), nil
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", errors.New("bad w format")
		}
		days := strings.Split(parts[1], ",")
		allowed := map[int]bool{}
		for _, s := range days {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 7 {
				return "", errors.New("bad weekday")
			}
			allowed[n] = true
		}

		d := start
		for {
			d = d.AddDate(0, 0, 1)
			wd := int(d.Weekday())
			if wd == 0 {
				wd = 7
			}
			if allowed[wd] && afterNow(d, now) {
				return d.Format("20060102"), nil
			}
		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("bad m format")
		}

		parseList := func(s string, min, max int) ([]int, error) {
			arr := strings.Split(s, ",")
			res := []int{}
			for _, v := range arr {
				n, err := strconv.Atoi(v)
				if err != nil || n < min || n > max {
					return nil, errors.New("bad list")
				}
				res = append(res, n)
			}
			return res, nil
		}

		days, err := parseList(parts[1], -31, 31)
		if err != nil {
			return "", err
		}

		months := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		if len(parts) == 3 {
			months, err = parseList(parts[2], 1, 12)
			if err != nil {
				return "", err
			}
		}

		sort.Ints(days)
		sort.Ints(months)

		d := start
		for {
			y, m := d.Year(), d.Month()

			for _, mo := range months {
				if int(mo) < int(m) && y == d.Year() {
					continue
				}

				for _, day := range days {
					var cand time.Time
					if day > 0 {
						cand = time.Date(y, time.Month(mo), day, 0, 0, 0, 0, time.UTC)
					} else {
						last := time.Date(y, time.Month(mo)+1, 0, 0, 0, 0, 0, time.UTC)
						cand = last.AddDate(0, 0, day+1)
					}

					if cand.Month() != time.Month(mo) {
						continue
					}

					if afterNow(cand, now) {
						return cand.Format("20060102"), nil
					}
				}
			}

			d = time.Date(y+1, 1, 1, 0, 0, 0, 0, time.UTC)
		}

	default:
		return "", errors.New("unsupported rule")
	}
}
