package models

import (
	"encoding"
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var _ encoding.TextMarshaler = (*Date)(nil)
var _ encoding.TextUnmarshaler = (*Date)(nil)

type Date struct {
	Year  *int
	Month time.Month
	Day   int
}

func (bd *Date) MarshalText() (text []byte, err error) {
	if bd.Year != nil {
		text = fmt.Appendf(nil, "%d-%d-%d", *bd.Year, bd.Month, bd.Day)
	} else {
		text = fmt.Appendf(nil, "%d-%d", bd.Month, bd.Day)
	}

	return
}

func (bd *Date) UnmarshalText(text []byte) (err error) {
	re, err := regexp.Compile("((?P<Year>[0-9]*)-)?(?P<Month>[0-9]{1,2})-(?P<Day>[0-9]{1,2})")
	if err != nil {
		return err
	}

	matches := re.FindSubmatch(text)

	day, err := strconv.Atoi(string(matches[len(matches)-1]))
	if err != nil {
		return err
	}
	bd.Day = day

	month, err := strconv.Atoi(string(matches[len(matches)-2]))
	if err != nil {
		return err
	}
	bd.Month = time.Month(month)

	rawYear := string(matches[len(matches)-3])
	if rawYear == "" {
		return nil
	}

	year, err := strconv.Atoi(rawYear)
	if err != nil {
		return err
	}

	if year != 0 {
		bd.Year = &year
	}

	return nil
}
