package printer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type RGB [3]int

var ansiNames = map[string]int{
	"black": 30, "red": 31, "green": 32, "yellow": 33,
	"blue": 34, "magenta": 35, "cyan": 36, "white": 37,
	"blackBright": 90, "gray": 90, "grey": 90,
	"redBright": 91, "greenBright": 92, "yellowBright": 93,
	"blueBright": 94, "magentaBright": 95, "cyanBright": 96, "whiteBright": 97,
}

var colorNames = map[string]RGB{
	"orange": {255, 165, 0}, "gold": {255, 215, 0}, "pink": {255, 192, 203},
	"purple": {128, 0, 128}, "violet": {238, 130, 238}, "indigo": {75, 0, 130},
	"teal": {0, 128, 128}, "navy": {0, 0, 128}, "maroon": {128, 0, 0},
	"olive": {128, 128, 0}, "lime": {0, 255, 0}, "silver": {192, 192, 192},
	"brown": {165, 42, 42}, "coral": {255, 127, 80}, "salmon": {250, 128, 114},
	"turquoise": {64, 224, 208}, "tan": {210, 180, 140}, "beige": {245, 245, 220},
	"crimson": {220, 20, 60}, "chocolate": {210, 105, 30}, "khaki": {240, 230, 140},
	"lavender": {230, 230, 250}, "plum": {221, 160, 221}, "orchid": {218, 112, 214},
	"skyblue": {135, 206, 235}, "steelblue": {70, 130, 180}, "slategray": {112, 128, 144},
	"black": {0, 0, 0}, "white": {255, 255, 255},
}

var ColorPalettes = map[string]map[string]RGB{
	"JetBrains": {
		"black":         {0, 0, 0},
		"red":           {119, 46, 44},
		"green":         {57, 81, 31},
		"yellow":        {92, 79, 23},
		"blue":          {36, 89, 128},
		"magenta":       {92, 64, 105},
		"cyan":          {21, 79, 79},
		"white":         {97, 97, 97},
		"blackBright":   {66, 66, 66},
		"redBright":     {184, 36, 33},
		"greenBright":   {69, 133, 0},
		"yellowBright":  {168, 123, 0},
		"blueBright":    {23, 120, 189},
		"magentaBright": {178, 71, 178},
		"cyanBright":    {0, 150, 150},
		"whiteBright":   {255, 255, 255},
	},
}

const ansiReset = "\x1b[0m"

func fgTrueColor(rgb RGB) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", rgb[0], rgb[1], rgb[2])
}

func bgTrueColor(rgb RGB) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", rgb[0], rgb[1], rgb[2])
}

func hexToRGB(hex string) (RGB, bool) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) == 3 {
		expanded := make([]byte, 0, 6)
		for i := 0; i < 3; i++ {
			expanded = append(expanded, hex[i], hex[i])
		}
		hex = string(expanded)
	}
	if len(hex) != 6 {
		return RGB{}, false
	}
	v, err := strconv.ParseInt(hex, 16, 32)
	if err != nil {
		return RGB{}, false
	}
	return RGB{int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff)}, true
}

func parseFuncArgs(val, prefix string) ([]float64, bool) {
	if !strings.HasPrefix(val, prefix) || !strings.HasSuffix(val, ")") {
		return nil, false
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(val, prefix), ")")
	parts := strings.Split(inner, ",")
	nums := make([]float64, 0, len(parts))
	for _, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil, false
		}
		nums = append(nums, f)
	}
	return nums, true
}

func hslToRgb(h, s, l float64) RGB {
	h /= 360
	s /= 100
	l /= 100
	if s == 0 {
		v := l * 255
		return RGB{int(v), int(v), int(v)}
	}
	var t2 float64
	if l < 0.5 {
		t2 = l * (1 + s)
	} else {
		t2 = l + s - l*s
	}
	t1 := 2*l - t2
	rgb := [3]float64{}
	for i := 0; i < 3; i++ {
		t3 := h + 1.0/3*(1-float64(i))
		if t3 < 0 {
			t3++
		}
		if t3 > 1 {
			t3--
		}
		var val float64
		switch {
		case 6*t3 < 1:
			val = t1 + (t2-t1)*6*t3
		case 2*t3 < 1:
			val = t2
		case 3*t3 < 2:
			val = t1 + (t2-t1)*(2.0/3-t3)*6
		default:
			val = t1
		}
		rgb[i] = val * 255
	}
	return RGB{int(math.Round(rgb[0])), int(math.Round(rgb[1])), int(math.Round(rgb[2]))}
}

func hsvToRgb(h, s, v float64) RGB {
	h /= 60
	s /= 100
	v /= 100
	i := int(math.Floor(h)) % 6
	if i < 0 {
		i += 6
	}
	f := h - math.Floor(h)
	p := 255 * v * (1 - s)
	q := 255 * v * (1 - s*f)
	t := 255 * v * (1 - s*(1-f))
	vv := v * 255
	table := [6]RGB{
		{int(vv), int(t), int(p)},
		{int(q), int(vv), int(p)},
		{int(p), int(vv), int(t)},
		{int(p), int(q), int(vv)},
		{int(t), int(p), int(vv)},
		{int(vv), int(p), int(q)},
	}
	return table[i]
}

func (p *Printer) Color(val string, bg bool) string {
	if val == "" {
		return ""
	}
	if strings.HasPrefix(val, "#") {
		if rgb, ok := hexToRGB(val); ok {
			if bg {
				return bgTrueColor(rgb)
			}
			return fgTrueColor(rgb)
		}
		return ""
	}
	if nums, ok := parseFuncArgs(val, "rgba("); ok && len(nums) >= 3 {
		rgb := RGB{int(nums[0]), int(nums[1]), int(nums[2])}
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if nums, ok := parseFuncArgs(val, "rgb("); ok && len(nums) >= 3 {
		rgb := RGB{int(nums[0]), int(nums[1]), int(nums[2])}
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if nums, ok := parseFuncArgs(val, "hsla("); ok && len(nums) >= 3 {
		rgb := hslToRgb(nums[0], nums[1], nums[2])
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if nums, ok := parseFuncArgs(val, "hsl("); ok && len(nums) >= 3 {
		rgb := hslToRgb(nums[0], nums[1], nums[2])
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if nums, ok := parseFuncArgs(val, "hsva("); ok && len(nums) >= 3 {
		rgb := hsvToRgb(nums[0], nums[1], nums[2])
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if nums, ok := parseFuncArgs(val, "hsv("); ok && len(nums) >= 3 {
		rgb := hsvToRgb(nums[0], nums[1], nums[2])
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if rgb, ok := p.palette[val]; ok {
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	if code, ok := ansiNames[val]; ok {
		if bg {
			code += 10
		}
		return fmt.Sprintf("\x1b[%dm", code)
	}
	if rgb, ok := colorNames[val]; ok {
		if bg {
			return bgTrueColor(rgb)
		}
		return fgTrueColor(rgb)
	}
	return ""
}
