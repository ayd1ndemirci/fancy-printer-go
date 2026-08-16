package printer

import (
	"regexp"
	"strconv"
	"strings"
)

var ansiCodeRegexp = regexp.MustCompile(`\x1b\[\d+(;\d+)*m`)

func CleanText(s string) string {
	return ansiCodeRegexp.ReplaceAllString(s, "")
}

type cssStyle struct {
	Color         string
	Background    string
	Bold          bool
	Italic        bool
	Underline     bool
	Strikethrough bool
	Padding       int
}

func parseCSS(css string) cssStyle {
	props := map[string]string{}
	for _, part := range strings.Split(css, ";") {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) < 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		if key == "" {
			continue
		}
		props[key] = val
	}

	style := cssStyle{}
	style.Color = firstNonEmpty(props["color"], props["font-color"], props["fontColor"])
	style.Background = firstNonEmpty(props["background"], props["background-color"], props["backgroundColor"])

	weight := firstNonEmpty(props["font-weight"], props["fontWeight"])
	if weight == "bold" || weight == "bolder" {
		style.Bold = true
	} else if n, err := strconv.Atoi(weight); err == nil && n >= 600 {
		style.Bold = true
	}

	fontStyle := firstNonEmpty(props["font-style"], props["fontStyle"])
	style.Italic = strings.Contains(fontStyle, "italic") || strings.Contains(fontStyle, "oblique")

	decoration := firstNonEmpty(props["text-decoration"], props["textDecoration"])
	style.Underline = strings.Contains(decoration, "underline") || strings.Contains(decoration, "under")
	style.Strikethrough = strings.Contains(decoration, "strikethrough") ||
		strings.Contains(decoration, "strike-through") ||
		strings.Contains(decoration, "linethrough") ||
		strings.Contains(decoration, "line-through")

	if p, err := strconv.Atoi(props["padding"]); err == nil && p > 0 {
		style.Padding = p
	}

	return style
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
