package printer

import (
	"strconv"
	"strings"
)

func (p *Printer) Css(css string) string {
	style := parseCSS(css)
	var b strings.Builder
	if style.Color != "" {
		b.WriteString(p.Color(style.Color, false))
	}
	if style.Bold {
		b.WriteString("\x1b[1m")
	}
	if style.Italic {
		b.WriteString("\x1b[3m")
	}
	if style.Background != "" {
		b.WriteString(p.Color(style.Background, true))
	}
	if style.Underline {
		b.WriteString("\x1b[4m")
	}
	if style.Strikethrough {
		b.WriteString("\x1b[9m")
	}
	return b.String()
}

func (p *Printer) Format(args ...any) (string, string) {
	var out, clean strings.Builder
	i := 0
	for i < len(args) {
		if i > 0 {
			out.WriteString(p.Options.Sep)
			clean.WriteString(p.Options.Sep)
		}
		text := args[i]
		s, isStr := text.(string)
		if !isStr {
			ins := p.Inspect(text)
			out.WriteString(ins)
			clean.WriteString(ins)
			i++
			continue
		}

		j := 0
		for j < len(s) {
			if s[j] == '%' && j+1 < len(s) && strings.IndexByte("cfdioOsv", s[j+1]) != -1 {
				verb := s[j+1]
				if i == len(args)-1 {

					out.WriteString(s[j : j+2])
					clean.WriteString(s[j : j+2])
					j += 2
					continue
				}
				i++
				val := args[i]
				styled, cleanVal := p.substituteValue(verb, val)
				out.WriteString(styled)
				clean.WriteString(cleanVal)
				j += 2
				continue
			}
			out.WriteByte(s[j])
			clean.WriteByte(s[j])
			j++
		}
		i++
	}
	return out.String(), clean.String()
}

func (p *Printer) substituteValue(verb byte, val any) (styled, clean string) {
	switch verb {
	case 'c':
		if cssStr, ok := val.(string); ok {
			return p.Css(cssStr), ""
		}
		return "", ""
	case 's':
		if str, ok := val.(string); ok {
			return str, str
		}
		v := p.Inspect(val)
		return v, v
	case 'd', 'i':
		if n, ok := toInt64(val); ok {
			v := strconv.FormatInt(n, 10)
			return v, v
		}
		v := p.Inspect(val)
		return v, v
	case 'f':
		if f, ok := toFloat64(val); ok {
			v := strconv.FormatFloat(f, 'f', -1, 64)
			return v, v
		}
		v := p.Inspect(val)
		return v, v
	default:
		v := p.Inspect(val)
		return v, v
	}
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case uint:
		return int64(n), true
	case uint8:
		return int64(n), true
	case uint16:
		return int64(n), true
	case uint32:
		return int64(n), true
	case uint64:
		return int64(n), true
	case float32:
		return int64(n), true
	case float64:
		return int64(n), true
	default:
		return 0, false
	}
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float32:
		return float64(n), true
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int8:
		return float64(n), true
	case int16:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint8:
		return float64(n), true
	case uint16:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	default:
		return 0, false
	}
}
