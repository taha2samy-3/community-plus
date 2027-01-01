package collectorfleettypes

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	// The image of SigNoz has no time zones of its own.
	_ "time/tzdata"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	TimeFormatAuto   = "auto"
	TimeFormatISO    = "iso8601"
	TimeFormatUnix   = "unix"
	TimeFormatUnixMs = "unix_ms"
	TimeFormatUnixUs = "unix_us"
	TimeFormatUnixNs = "unix_ns"
)

// timeLayout is one way to write a time. Text that pattern does not match is left alone,
// because a collector logs an error for each text that it cannot read.
type timeLayout struct {
	pattern   string
	statement string
	read      func(string) (time.Time, error)
	re        *regexp.Regexp
}

func newTimeLayout(pattern, statement string, read func(string) (time.Time, error)) timeLayout {
	return timeLayout{pattern: pattern, statement: statement, read: read, re: regexp.MustCompile(pattern)}
}

// timeLayouts are all the ways to write a time in a format, which is a name or a layout with
// the directives of strptime. The zone is for text that has none of its own.
func timeLayouts(format, zone string) ([]timeLayout, error) {
	invalid := func(format string, args ...any) ([]timeLayout, error) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
	}
	if zone == "" {
		zone = "UTC"
	}
	location, err := time.LoadLocation(zone)
	if err != nil || zone == "Local" {
		return invalid("there is no time zone %q, so use a name such as Africa/Cairo", zone)
	}
	written := func(layouts ...string) ([]timeLayout, error) {
		var out []timeLayout
		for _, layout := range layouts {
			read, err := strptimeLayout(layout, location)
			if err != nil {
				return nil, err
			}
			out = append(out, read)
		}
		return out, nil
	}
	isoLayouts := []string{"%Y-%m-%dT%H:%M:%S%z", "%Y-%m-%dT%H:%M:%S", "%Y-%m-%d %H:%M:%S%z", "%Y-%m-%d %H:%M:%S"}

	switch format {
	case TimeFormatISO:
		return written(isoLayouts...)
	case TimeFormatUnix, TimeFormatUnixMs:
		return []timeLayout{unixLayout(format, `^\d+([.]\d+)?$`)}, nil
	case TimeFormatUnixUs, TimeFormatUnixNs:
		return []timeLayout{unixLayout(format, `^\d+$`)}, nil
	case TimeFormatAuto:
		out, err := written(isoLayouts...)
		// The number of digits tells the unit, for every time between 2001 and 2286.
		return append(out,
			unixLayout(TimeFormatUnix, `^\d{10}([.]\d+)?$`),
			unixLayout(TimeFormatUnixMs, `^\d{13}([.]\d+)?$`),
			unixLayout(TimeFormatUnixUs, `^\d{16}$`),
			unixLayout(TimeFormatUnixNs, `^\d{19}$`),
		), err
	}
	if strings.Contains(format, "%") {
		return written(format)
	}
	return invalid("the format must be auto, iso8601, unix, unix_ms, unix_us, unix_ns or a layout such as %%Y-%%m-%%d %%H:%%M:%%S")
}

func unixLayout(format, pattern string) timeLayout {
	whole := func(unit int64) func(string) (time.Time, error) {
		return func(text string) (time.Time, error) {
			number, err := strconv.ParseInt(text, 10, 64)
			return time.Unix(0, number*unit).UTC(), err
		}
	}
	decimal := func(unit time.Duration) func(string) (time.Time, error) {
		return func(text string) (time.Time, error) {
			number, err := strconv.ParseFloat(text, 64)
			return time.Unix(0, int64(number*float64(unit))).UTC(), err
		}
	}
	switch format {
	case TimeFormatUnix:
		return newTimeLayout(pattern, `set({log}time_unix_nano, Int(Double({in}) * 1000000000.0))`, decimal(time.Second))
	case TimeFormatUnixMs:
		return newTimeLayout(pattern, `set({log}time_unix_nano, Int(Double({in}) * 1000000.0))`, decimal(time.Millisecond))
	case TimeFormatUnixUs:
		return newTimeLayout(pattern, `set({log}time_unix_nano, Int({in}) * 1000)`, whole(1000))
	default:
		return newTimeLayout(pattern, `set({log}time_unix_nano, Int({in}))`, whole(1))
	}
}

// strptimeDirective has the text that a directive matches, and how Go writes it. More than one
// Go layout are tried in their order.
type strptimeDirective struct {
	pattern string
	layouts []string
}

const (
	dayNamePattern = `[A-Za-z]{3}`
	numberUpTo99   = `\d{1,2}`
	fraction       = `([.,]\d{1,9})?`
)

// strptimeDirectives are those of the Time function of collectors.
var strptimeDirectives = map[byte]strptimeDirective{
	'Y': {`\d{4}`, []string{"2006"}},
	'y': {`\d{2}`, []string{"06"}},
	'm': {numberUpTo99, []string{"1"}},
	'q': {numberUpTo99, []string{"1"}},
	'b': {dayNamePattern, []string{"Jan"}},
	'h': {dayNamePattern, []string{"Jan"}},
	'B': {`[A-Za-z]{3,9}`, []string{"January"}},
	'd': {numberUpTo99, []string{"2"}},
	'e': {` ?` + numberUpTo99, []string{"_2"}},
	'g': {numberUpTo99, []string{"2"}},
	'a': {dayNamePattern, []string{"Mon"}},
	'A': {`[A-Za-z]{6,9}`, []string{"Monday"}},
	'H': {numberUpTo99, []string{"15"}},
	'I': {numberUpTo99, []string{"3"}},
	'l': {numberUpTo99, []string{"3"}},
	'p': {`(AM|PM)`, []string{"PM"}},
	'P': {`(am|pm)`, []string{"pm"}},
	'M': {numberUpTo99, []string{"4"}},
	'S': {numberUpTo99 + fraction, []string{"5"}},
	'z': {`(Z|[+-]\d{2}(:?\d{2})?)`, []string{"Z0700", "Z07:00", "Z07"}},
	'Z': {`[A-Z]{3,5}`, []string{"MST"}},
	'i': {`[+-]\d{2}`, []string{"-07"}},
	'j': {`[+-]\d{2}:\d{2}`, []string{"-07:00"}},
	'k': {`[+-]\d{2}:\d{2}:\d{2}`, []string{"-07:00:00"}},
	'w': {`[+-]\d{6}`, []string{"-070000"}},
	'D': {`\d{1,2}/\d{1,2}/(\d{4}|\d{2})`, []string{"1/2/2006", "1/2/06"}},
	'x': {`\d{1,2}/\d{1,2}/(\d{4}|\d{2})`, []string{"1/2/2006", "1/2/06"}},
	'F': {`\d{4}-\d{1,2}-\d{1,2}`, []string{"2006-1-2"}},
	'T': {`\d{1,2}:\d{1,2}:\d{1,2}` + fraction, []string{"15:4:5"}},
	'X': {`\d{1,2}:\d{1,2}:\d{1,2}` + fraction, []string{"15:4:5"}},
	'r': {`\d{1,2}:\d{1,2}:\d{1,2} (am|pm)`, []string{"3:4:5 pm"}},
	'R': {`\d{1,2}:\d{1,2}`, []string{"15:4"}},
	'c': {`[A-Za-z]{3} [A-Za-z]{3} \d{1,2} \d{1,2}:\d{1,2}:\d{1,2} \d{4}`, []string{"Mon Jan 2 15:4:5 2006"}},
	'n': {`\n`, []string{"\n"}},
	't': {`\t`, []string{"\t"}},
	'%': {`%`, []string{"%"}},
}

// fractionDirectives follow a dot or a comma: milliseconds, microseconds and nanoseconds. Each
// of them reads any number of digits.
var fractionDirectives = map[byte]string{'L': "999", 'f': "999999", 's': "999999999"}

func strptimeLayout(layout string, location *time.Location) (timeLayout, error) {
	invalid := func(format string, args ...any) (timeLayout, error) {
		return timeLayout{}, errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
	}
	if strings.ContainsAny(layout, "0123456789") {
		return invalid("write the layout %q with directives such as %%Y, and without digits", layout)
	}
	pattern, native := "^", []string{""}
	add := func(text string, layouts ...string) {
		pattern += text
		var next []string
		for _, start := range native {
			for _, end := range layouts {
				next = append(next, start+end)
			}
		}
		native = next
	}
	for i := 0; i < len(layout); i++ {
		isFraction := (layout[i] == '.' || layout[i] == ',') && i+2 < len(layout) && layout[i+1] == '%' && fractionDirectives[layout[i+2]] != ""
		switch {
		case isFraction:
			// %S has read it already when it is right before.
			if strings.HasSuffix(pattern, fraction) {
				pattern = strings.TrimSuffix(pattern, fraction)
			}
			add(fraction, string(layout[i])+fractionDirectives[layout[i+2]])
			i += 2
		case layout[i] != '%':
			add(regexp.QuoteMeta(layout[i:i+1]), layout[i:i+1])
		case i+1 == len(layout):
			return invalid("the layout %q ends in the middle of a directive", layout)
		default:
			i++
			directive, ok := strptimeDirectives[layout[i]]
			if !ok && fractionDirectives[layout[i]] != "" {
				return invalid("%%%c must follow a dot or a comma, as in %%S.%%%c", layout[i], layout[i])
			}
			if !ok {
				return invalid("collectors cannot read %%%c", layout[i])
			}
			add(directive.pattern, directive.layouts...)
		}
	}
	return newTimeLayout(pattern+"$", fmt.Sprintf("set({log}time, Time({in}, %q, %q))", layout, location), func(text string) (time.Time, error) {
		var read time.Time
		var err error
		for _, layout := range native {
			if read, err = readTime(layout, text, location); err == nil {
				return read.UTC(), nil
			}
		}
		return read, err
	}), nil
}

// readTime does what collectors do with the name of a zone, and with a time without a year.
func readTime(layout, text string, location *time.Location) (time.Time, error) {
	read, err := time.ParseInLocation(layout, text, location)
	if err != nil {
		return read, err
	}
	zone, offset := read.Zone()
	if own, _ := read.In(location).Zone(); offset == 0 && zone != "UTC" && zone != own {
		named, err := time.LoadLocation(zone)
		if err != nil {
			return read, err
		}
		if read, err = time.ParseInLocation(layout, text, named); err != nil {
			return read, err
		}
	}
	if read.Year() > 0 {
		return read, nil
	}
	now := time.Now()
	read = read.AddDate(now.Year()-read.Year(), 0, 0)
	if read.After(now.AddDate(0, 0, 7)) {
		read = read.AddDate(-1, 0, 0)
	}
	return read, nil
}
