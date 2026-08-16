package printer

import (
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const callerSkip = 5

func callerFrame() (file string, line int, fnName string, ok bool) {
	pc, file, line, ok := runtime.Caller(callerSkip)
	if !ok {
		return "", 0, "", false
	}
	fnName = "??"
	if fn := runtime.FuncForPC(pc); fn != nil {
		name := fn.Name()
		if idx := strings.LastIndex(name, "."); idx != -1 {
			fnName = name[idx+1:]
		} else {
			fnName = name
		}
	}
	return file, line, fnName, true
}

type dateComponent struct{}

func (dateComponent) DefaultOptions() Options {
	return Options{"background": "blueBright", "bold": true, "padding": 1, "month": "short", "day": "numeric"}
}

func (dateComponent) Get(opts Options, _ *Printer) string {
	now := time.Now()
	day := opts.str("day", "numeric")
	month := opts.str("month", "short")

	var monthStr string
	if month == "long" {
		monthStr = now.Month().String()
	} else {
		monthStr = now.Month().String()[:3]
	}
	var dayStr string
	if day == "2-digit" {
		dayStr = strconv.Itoa(now.Day())
		if len(dayStr) < 2 {
			dayStr = "0" + dayStr
		}
	} else {
		dayStr = strconv.Itoa(now.Day())
	}
	return monthStr + " " + dayStr
}

type timeComponent struct{}

func (timeComponent) DefaultOptions() Options {
	return Options{"background": "blue", "bold": true, "padding": 1, "hour": true, "minute": true, "second": true}
}

func (timeComponent) Get(opts Options, _ *Printer) string {
	now := time.Now()
	hour12 := opts.boolean("hour12", false)

	type field struct {
		name string
		val  int
	}
	fields := []field{
		{"date", now.Day()},
		{"hour", now.Hour()},
		{"minute", now.Minute()},
		{"second", now.Second()},
		{"millisecond", now.Nanosecond() / 1e6},
	}

	var b strings.Builder
	k := 0
	for _, f := range fields {
		if !opts.boolean(f.name, f.name == "hour" || f.name == "minute" || f.name == "second") {
			continue
		}
		val := f.val
		if f.name == "hour" && hour12 && val > 12 {
			val -= 12
		}
		length := opts.integer(f.name+"Length", 2)
		s := strconv.Itoa(val)
		for len(s) < length {
			s = "0" + s
		}
		if len(s) > length {
			s = s[:length]
		}
		if k > 0 {
			if f.name == "millisecond" {
				b.WriteString(".")
			} else {
				b.WriteString(":")
			}
		}
		b.WriteString(s)
		k++
	}
	if hour12 {
		if now.Hour() >= 12 {
			b.WriteString(" PM")
		} else {
			b.WriteString(" AM")
		}
	}
	return b.String()
}

var processStart = time.Now()

type uptimeComponent struct{}

func (uptimeComponent) DefaultOptions() Options {
	return Options{
		"day": false, "hour": true, "minute": true, "second": true, "millisecond": true,
		"millisecondLength": 2, "background": "cyan", "bold": true, "padding": 1,
	}
}

func (uptimeComponent) Get(opts Options, _ *Printer) string {
	elapsed := time.Since(processStart)
	ms := elapsed.Milliseconds()

	type unit struct {
		name string
		div  int64
	}
	units := []unit{
		{"day", 1000 * 60 * 60 * 24},
		{"hour", 1000 * 60 * 60},
		{"minute", 1000 * 60},
		{"second", 1000},
		{"millisecond", 1},
	}

	var b strings.Builder
	remaining := ms
	for i, u := range units {
		val := remaining / u.div
		remaining -= val * u.div
		if !opts.boolean(u.name, u.name == "hour" || u.name == "minute" || u.name == "second" || u.name == "millisecond") {
			continue
		}
		length := opts.integer(u.name+"Length", 2)
		s := strconv.FormatInt(val, 10)
		for len(s) < length {
			s = "0" + s
		}
		if len(s) > length {
			s = s[:length]
		}
		b.WriteString(s)
		if i != len(units)-1 {
			if u.name == "second" {
				b.WriteString(".")
			} else {
				b.WriteString(":")
			}
		}
	}
	return strings.TrimRight(b.String(), ":.")
}

type filenameComponent struct{}

func (filenameComponent) DefaultOptions() Options {
	return Options{"basename": true, "extension": true, "color": "red", "bold": true}
}

func (filenameComponent) Get(opts Options, _ *Printer) string {
	file, _, _, ok := callerFrame()
	if !ok || file == "" {
		file = "??.go"
	}
	base := opts.str("base", "")
	if base != "" && strings.HasPrefix(file, base) {
		file = file[len(base):]
	}
	if opts.boolean("basename", true) {
		file = filepath.Base(file)
	}
	if !opts.boolean("extension", true) {
		ext := filepath.Ext(file)
		file = strings.TrimSuffix(file, ext)
	}
	return file
}

type functionComponent struct{}

func (functionComponent) DefaultOptions() Options { return Options{} }

func (functionComponent) Get(_ Options, _ *Printer) string {
	_, _, fnName, ok := callerFrame()
	if !ok {
		return "??"
	}
	return fnName
}

type lineComponent struct{}

func (lineComponent) DefaultOptions() Options {
	return Options{"color": "red", "bold": true}
}

func (lineComponent) Get(_ Options, _ *Printer) string {
	_, line, _, ok := callerFrame()
	if !ok {
		return "??"
	}
	return strconv.Itoa(line)
}

type columnComponent struct{}

func (columnComponent) DefaultOptions() Options {
	return Options{"color": "red", "bold": true}
}

func (columnComponent) Get(_ Options, _ *Printer) string {
	return "??"
}

type namespaceComponent struct{}

func (namespaceComponent) DefaultOptions() Options {
	return Options{"background": "magenta", "bold": true, "padding": 0, "before": "", "after": " "}
}

func (namespaceComponent) Get(opts Options, p *Printer) string {
	ns := p.Options.NamespaceValue
	if ns == "" {
		return ""
	}
	return opts.str("before", "") + ns + opts.str("after", " ")
}

type tagComponent struct{}

func (tagComponent) DefaultOptions() Options {
	return Options{"padding": 2, "bold": true}
}

func (tagComponent) Get(opts Options, p *Printer) string {
	tag := p.Options.CurrentTag
	if tag == nil {
		return "??"
	}
	padding := 2
	if tag.Padding != nil {
		padding = *tag.Padding
	}
	opts["padding"] = padding
	opts["background"] = tag.Background

	opts["color"] = tag.Color
	bold := true
	if tag.Bold != nil {
		bold = *tag.Bold
	}
	opts["bold"] = bold
	opts["italic"] = tag.Italic
	opts["underline"] = tag.Underline
	opts["strikethrough"] = tag.Strikethrough
	return tag.Text
}
