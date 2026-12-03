package toml

import (
	"errors"
	"regexp"
	"strconv"
	"time"
)

// Shapes of the four TOML datetime forms. Fractional seconds are kept to
// millisecond precision by truncation in readTime.
var (
	dateRe   = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})`)
	timeRe   = regexp.MustCompile(`^([0-9]{2}):([0-9]{2}):([0-9]{2})(\.[0-9]+)?`)
	offsetRe = regexp.MustCompile(`^([Zz]|[+-][0-9]{2}:[0-9]{2})`)
)

// parseDateTime parses an offset date-time, local date-time, local date, or
// local time at pos. Offset date-times and local date-times take 'T', 't', or
// a space as the separator and are encoded with 'T'.
func (p *parser) parseDateTime() (Value, error) {
	dm := dateRe.FindStringSubmatch(p.src[p.pos:])
	if dm == nil {
		clock, err := p.readTime()
		if err != nil {
			return nil, err
		}
		return Scalar{Type: "time-local", Value: clock}, nil
	}

	if err := validateDate(dm[1], dm[2], dm[3]); err != nil {
		return nil, p.errorf("%v", err)
	}
	date := dm[0]
	p.pos += len(date)
	if !p.atTimeSeparator() {
		return Scalar{Type: "date-local", Value: date}, nil
	}
	p.pos++

	clock, err := p.readTime()
	if err != nil {
		return nil, err
	}
	offset, hasOffset, err := p.readOffset()
	if err != nil {
		return nil, err
	}
	text := date + "T" + clock
	if hasOffset {
		return Scalar{Type: "datetime", Value: text + offset}, nil
	}
	return Scalar{Type: "datetime-local", Value: text}, nil
}

// atTimeSeparator reports whether pos holds the 'T' or space that introduces
// a time part. A space counts only when a digit follows it.
func (p *parser) atTimeSeparator() bool {
	if p.eof() {
		return false
	}
	switch p.peek() {
	case 'T', 't':
		return true
	case ' ':
		c := p.peekAt(1)
		return c >= '0' && c <= '9'
	}
	return false
}

// readTime parses HH:MM:SS with optional fractional seconds at pos. It
// validates component ranges and truncates fractional seconds to three
// digits. It returns the canonical time text.
func (p *parser) readTime() (string, error) {
	tm := timeRe.FindStringSubmatch(p.src[p.pos:])
	if tm == nil {
		return "", p.errorf("expected a time in HH:MM:SS form")
	}
	hour, _ := strconv.Atoi(tm[1])
	minute, _ := strconv.Atoi(tm[2])
	second, _ := strconv.Atoi(tm[3])
	if hour > 23 || minute > 59 || second > 60 {
		return "", p.errorf("time %s has an out-of-range component", tm[0])
	}

	fraction := ""
	if tm[4] != "" {
		digits := tm[4][1:]
		if len(digits) > 3 {
			digits = digits[:3]
		}
		fraction = "." + digits
	}
	p.pos += len(tm[0])
	return tm[1] + ":" + tm[2] + ":" + tm[3] + fraction, nil
}

// readOffset parses a UTC 'Z' or a +HH:MM / -HH:MM offset at pos, if one is
// present. It returns the offset text with 'z' normalized to 'Z'.
func (p *parser) readOffset() (string, bool, error) {
	om := offsetRe.FindString(p.src[p.pos:])
	if om == "" {
		return "", false, nil
	}
	if om == "z" || om == "Z" {
		p.pos++
		return "Z", true, nil
	}
	hours, _ := strconv.Atoi(om[1:3])
	minutes, _ := strconv.Atoi(om[4:6])
	if hours > 23 || minutes > 59 {
		return "", false, p.errorf("offset %s has an out-of-range component", om)
	}
	p.pos += len(om)
	return om, true, nil
}

// validateDate checks that the year, month, and day form a real calendar
// date. Any four-digit year is allowed.
func validateDate(yearText, monthText, dayText string) error {
	year, _ := strconv.Atoi(yearText)
	month, _ := strconv.Atoi(monthText)
	day, _ := strconv.Atoi(dayText)
	if month < 1 || month > 12 {
		return errDateRange
	}
	lastDay := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day < 1 || day > lastDay {
		return errDateRange
	}
	return nil
}

var errDateRange = errors.New("date has an out-of-range component")
