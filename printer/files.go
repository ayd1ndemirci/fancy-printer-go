package printer

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func (p *Printer) AddFile(filename string) *Printer {
	for _, s := range p.streams {
		if s.key == filename {
			panic(fmt.Sprintf("printer: file stream %q already exists", filename))
		}
	}
	p.streams = append(p.streams, streamEntry{
		key: filename,
		fn: func(_, clean string, _ LogLevel, _ *Printer) {
			f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return
			}
			defer f.Close()
			f.WriteString(clean)
		},
	})
	return p
}

func (p *Printer) RemoveFile(filename string) *Printer {
	for i, s := range p.streams {
		if s.key == filename {
			p.streams = append(p.streams[:i], p.streams[i+1:]...)
			return p
		}
	}
	panic(fmt.Sprintf("printer: file stream %q does not exist", filename))
}

type PeriodicLoggerOptions struct {
	Folder string
	Format string
	Month  string
	Day    string
}

func buildPeriodicFileName(folder, format, chr string, month, day string, now time.Time) string {
	full := regexp.MustCompile(regexp.QuoteMeta(chr) + `(date|month|[DMYShms]+)`)
	name := full.ReplaceAllStringFunc(format, func(m string) string {
		token := m[len(chr):]
		switch token {
		case "date":
			return weekdayName(now.Weekday(), day)
		case "month":
			return monthName(now.Month(), month)
		default:
			return padToken(token, now)
		}
	})
	folder = strings.TrimRight(folder, "/\\")
	return folder + "/" + name
}

func padToken(token string, now time.Time) string {
	var val int
	switch token[0] {
	case 'D':
		val = now.Day()
	case 'M':
		val = int(now.Month())
	case 'Y':
		val = now.Year()
	case 'S':
		val = now.Nanosecond() / 1e6
	case 'h':
		val = now.Hour()
	case 'm':
		val = now.Minute()
	case 's':
		val = now.Second()
	}
	s := strconv.Itoa(val)
	length := len(token)
	for len(s) < length {
		s = "0" + s
	}
	if len(s) > length {
		s = s[len(s)-length:]
	}
	return s
}

func weekdayName(w time.Weekday, style string) string {
	full := w.String()
	switch style {
	case "short":
		return full[:3]
	case "narrow":
		return full[:1]
	default:
		return full
	}
}

func monthName(m time.Month, style string) string {
	full := m.String()
	switch style {
	case "short":
		return full[:3]
	case "narrow":
		return full[:1]
	default:
		return full
	}
}

func (p *Printer) MakeLoggerFile(opts PeriodicLoggerOptions) *Printer {
	chr := p.Options.ComponentSymbol
	if opts.Folder == "" {
		opts.Folder = "./logs"
	}
	if opts.Format == "" {
		opts.Format = "log-" + chr + "DD-" + chr + "MM-" + chr + "YYYY.log"
	}
	if opts.Month == "" {
		opts.Month = "long"
	}
	if opts.Day == "" {
		opts.Day = "long"
	}

	const key = "__periodic__"
	for _, s := range p.streams {
		if s.key == key {
			return p
		}
	}

	var currentFile string
	var currentHandle *os.File

	p.streams = append(p.streams, streamEntry{
		key: key,
		fn: func(_, clean string, _ LogLevel, _ *Printer) {
			now := time.Now()
			file := buildPeriodicFileName(opts.Folder, opts.Format, chr, opts.Month, opts.Day, now)
			if file != currentFile {
				if currentHandle != nil {
					currentHandle.Close()
				}
				dir := filepath.Dir(file)
				if err := os.MkdirAll(dir, 0755); err != nil {
					return
				}
				f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				if err != nil {
					return
				}
				currentHandle = f
				currentFile = file
			}
			currentHandle.WriteString(clean)
		},
	})
	return p
}

type HashedLoggerOptions struct {
	Folder string
	Format string
	Radix  int
	Divide int
}

func (p *Printer) MakeHashedLoggerFile(opts HashedLoggerOptions) *Printer {
	chr := p.Options.ComponentSymbol
	if opts.Folder == "" {
		opts.Folder = "./logs"
	}
	if opts.Radix == 0 {
		opts.Radix = 16
	}
	if opts.Divide == 0 {
		opts.Divide = 3
	}
	if opts.Format == "" {
		opts.Format = "log-" + chr + "t.log"
	}

	if err := os.MkdirAll(opts.Folder, 0755); err != nil {
		panic(err)
	}
	divisor := int64(math.Pow10(opts.Divide))
	encoded := strconv.FormatInt(time.Now().UnixMilli()/divisor, opts.Radix)
	folder := strings.TrimRight(opts.Folder, "/\\")
	name := strings.ReplaceAll(opts.Format, chr+"t", encoded)
	file := folder + "/" + name
	return p.AddFile(file)
}
