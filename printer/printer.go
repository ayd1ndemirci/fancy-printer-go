package printer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

type LogLevel string

const (
	LevelLog   LogLevel = "log"
	LevelInfo  LogLevel = "info"
	LevelWarn  LogLevel = "warn"
	LevelError LogLevel = "error"
	LevelDebug LogLevel = "debug"
)

type Tag struct {
	Text          string
	Color         string
	Background    string
	TextColor     string
	Bold          *bool
	Italic        bool
	Underline     bool
	Strikethrough bool
	Padding       *int
	Assert        bool
	Level         LogLevel
}

func (t Tag) clone() *Tag {
	c := t
	return &c
}

type GlobalOptions struct {
	ComponentSymbol        string
	AllowSubstitutions     bool
	AllowTextSubstitutions bool
	NamespaceValue         string
	Format                 string
	End                    string
	Sep                    string
	ObjectDepth            int
	DefaultTag             string
	DefaultWarnTag         string
	CurrentTag             *Tag
}

func defaultGlobalOptions() *GlobalOptions {
	return &GlobalOptions{
		ComponentSymbol:        "$",
		AllowSubstitutions:     true,
		AllowTextSubstitutions: false,
		NamespaceValue:         "",
		Format:                 "$namespace$date $time $tag $text",
		End:                    "\n",
		Sep:                    " ",
		ObjectDepth:            2,
		DefaultTag:             "log",
		DefaultWarnTag:         "warn",
	}
}

type StreamFunc func(text, clean string, level LogLevel, p *Printer)

type streamEntry struct {
	key string
	fn  StreamFunc
}

type partKind int

const (
	kindLiteral partKind = iota
	kindText
	kindComponent
)

type formatPart struct {
	kind          partKind
	text          string
	componentName string
}

type substitution struct {
	name  string
	value func(p *Printer) string
}

type Printer struct {
	Options *GlobalOptions

	Stdout io.Writer
	Stderr io.Writer

	tags    map[string]*Tag
	tagKeys []string

	components     map[string]Component
	componentNames []string
	componentOpts  map[string]Options

	subs []substitution

	parsed []formatPart

	streams []streamEntry

	palette map[string]RGB

	group int

	stdinReader *bufio.Reader
	stdin       io.Reader

	inlineCache *Printer
}

func NewEmpty() *Printer {
	p := &Printer{
		Options:       defaultGlobalOptions(),
		Stdout:        os.Stdout,
		Stderr:        os.Stderr,
		tags:          map[string]*Tag{},
		components:    map[string]Component{},
		componentOpts: map[string]Options{},
		palette:       map[string]RGB{},
		stdin:         os.Stdin,
	}
	p.streams = []streamEntry{{key: "default", fn: p.defaultStream}}
	p.parse()
	return p
}

func (p *Printer) defaultStream(text, _ string, level LogLevel, _ *Printer) {
	w := p.Stdout
	if level == LevelError {
		w = p.Stderr
	}
	fmt.Fprint(w, text)
}

func (p *Printer) AddTag(name string, tag Tag) *Printer {
	if _, exists := p.tags[name]; exists {
		panic(fmt.Sprintf("printer: tag %q already exists", name))
	}
	p.tags[name] = tag.clone()
	p.tagKeys = append(p.tagKeys, name)
	return p
}

func (p *Printer) RemoveTag(names ...string) *Printer {
	for _, name := range names {
		if _, exists := p.tags[name]; !exists {
			panic(fmt.Sprintf("printer: tag %q does not exist", name))
		}
		delete(p.tags, name)
		for i, k := range p.tagKeys {
			if k == name {
				p.tagKeys = append(p.tagKeys[:i], p.tagKeys[i+1:]...)
				break
			}
		}
	}
	return p
}

func (p *Printer) GetTags() []string {
	out := make([]string, len(p.tagKeys))
	copy(out, p.tagKeys)
	return out
}

func (p *Printer) GetTag(name string) *Tag {
	t, ok := p.tags[name]
	if !ok {
		panic(fmt.Sprintf("printer: tag %q does not exist", name))
	}
	return t
}

func (p *Printer) HasTag(name string) bool {
	_, ok := p.tags[name]
	return ok
}

func (p *Printer) AddComponent(name string, c Component) *Printer {
	if _, exists := p.components[name]; exists {
		panic(fmt.Sprintf("printer: component %q already exists", name))
	}
	p.components[name] = c
	p.componentNames = append(p.componentNames, name)
	sortByLengthDesc(p.componentNames)
	p.componentOpts[name] = c.DefaultOptions().clone()
	p.parse()
	return p
}

func (p *Printer) AddCallbackComponent(name string, fn func() any) *Printer {
	return p.AddComponent(name, &CallbackComponent{Fn: fn})
}

func (p *Printer) RemoveComponent(names ...string) *Printer {
	for _, name := range names {
		if _, exists := p.components[name]; !exists {
			continue
		}
		delete(p.components, name)
		delete(p.componentOpts, name)
		for i, n := range p.componentNames {
			if n == name {
				p.componentNames = append(p.componentNames[:i], p.componentNames[i+1:]...)
				break
			}
		}
	}
	p.parse()
	return p
}

func (p *Printer) GetComponents() []string {
	out := make([]string, len(p.componentNames))
	copy(out, p.componentNames)
	return out
}

func (p *Printer) HasComponent(name string) bool {
	_, ok := p.components[name]
	return ok
}

func (p *Printer) Component(name string) Options {
	opts, ok := p.componentOpts[name]
	if !ok {
		panic(fmt.Sprintf("printer: component %q does not exist", name))
	}
	return opts
}

func sortByLengthDesc(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && len(s[j]) > len(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func (p *Printer) AddSubstitution(name string, value func(p *Printer) string) *Printer {
	for _, s := range p.subs {
		if s.name == name {
			panic(fmt.Sprintf("printer: substitution %q already exists", name))
		}
	}
	p.subs = append(p.subs, substitution{name: name, value: value})
	return p
}

func (p *Printer) AddStyle(name string, css string) *Printer {
	return p.AddSubstitution(name, func(pp *Printer) string {
		return ansiReset + pp.Css(css)
	})
}

func (p *Printer) RemoveSubstitution(name string) *Printer {
	for i, s := range p.subs {
		if s.name == name {
			p.subs = append(p.subs[:i], p.subs[i+1:]...)
			return p
		}
	}
	panic(fmt.Sprintf("printer: substitution %q does not exist", name))
}

func (p *Printer) RemoveAllSubstitutions() *Printer {
	p.subs = nil
	return p
}

func (p *Printer) AddDefaultSubstitutions(character string) *Printer {
	base := []struct{ k, css string }{
		{"0", "color: #000000"}, {"1", "color: #0000AA"}, {"2", "color: #00AA00"}, {"3", "color: #00AAAA"},
		{"4", "color: #AA0000"}, {"5", "color: #AA00AA"}, {"6", "color: #FFAA00"}, {"7", "color: #AAAAAA"},
		{"8", "color: #555555"}, {"9", "color: #5555FF"}, {"a", "color: #55FF55"}, {"b", "color: #55FFFF"},
		{"c", "color: #FF5555"}, {"d", "color: #FF55FF"}, {"e", "color: #FFFF55"}, {"f", "color: #FFFFFF"},
		{"l", "font-weight: bold"}, {"m", "text-decoration: line-through"},
		{"n", "text-decoration: underline"}, {"o", "font-style: italic"}, {"r", ""},
	}
	for _, b := range base {
		p.AddStyle(character+b.k, b.css)
	}
	p.AddSubstitution(character+"t", func(pp *Printer) string {
		if pp.Options.CurrentTag == nil {
			return ""
		}
		return ansiReset + pp.Color(pp.Options.CurrentTag.TextColor, false)
	})
	return p
}

func (p *Printer) ApplySubstitutions(text string) string {
	if !p.Options.AllowSubstitutions {
		return text
	}
	for _, s := range p.subs {
		if strings.Contains(text, s.name) {
			text = strings.ReplaceAll(text, s.name, s.value(p))
		}
	}
	return text
}

func (p *Printer) CleanSubstitutions(text string) string {
	if !p.Options.AllowTextSubstitutions {
		return text
	}
	for _, s := range p.subs {
		text = strings.ReplaceAll(text, s.name, "")
	}
	return text
}

func (p *Printer) parse() {
	symbol := p.Options.ComponentSymbol
	if symbol == "" {
		symbol = "$"
	}
	format := p.Options.Format

	p.parsed = p.parsed[:0]
	segments := strings.Split(format, symbol)
	if segments[0] != "" {
		p.parsed = append(p.parsed, formatPart{kind: kindLiteral, text: segments[0]})
	}
	for _, sp := range segments[1:] {
		if strings.HasPrefix(sp, "text") {
			p.parsed = append(p.parsed, formatPart{kind: kindText, text: sp[len("text"):]})
			continue
		}
		matched := ""
		for _, name := range p.componentNames {
			if strings.HasPrefix(sp, name) {
				matched = name
				break
			}
		}
		if matched != "" {
			p.parsed = append(p.parsed, formatPart{kind: kindComponent, componentName: matched, text: sp[len(matched):]})
		} else {
			p.parsed = append(p.parsed, formatPart{kind: kindLiteral, text: symbol + sp})
		}
	}
}

func (p *Printer) SyncFormat() *Printer {
	p.parse()
	return p
}

func (p *Printer) getComponentValue(name string) (string, string) {
	comp, ok := p.components[name]
	if !ok {
		return "", ""
	}
	opts := p.componentOpts[name]
	text := comp.Get(opts, p)
	if text == "" {
		return "", ""
	}
	text = p.ApplySubstitutions(text)
	cleaned := p.CleanSubstitutions(text)

	padding := opts.integer("padding", 0)
	if padding > 0 {
		pad := strings.Repeat(" ", padding)
		text = pad + text + pad
	}

	bg := opts.str("background", "")
	fg := opts.str("color", "")
	italic := opts.boolean("italic", false)
	underline := opts.boolean("underline", false)
	strike := opts.boolean("strikethrough", false)
	bold := opts.boolean("bold", false)

	var codes strings.Builder
	if bg != "" {
		codes.WriteString(p.Color(bg, true))
	}
	if fg != "" {
		codes.WriteString(p.Color(fg, false))
	}
	if italic {
		codes.WriteString("\x1b[3m")
	}
	if underline {
		codes.WriteString("\x1b[4m")
	}
	if strike {
		codes.WriteString("\x1b[9m")
	}
	if bold {
		codes.WriteString("\x1b[1m")
	}
	if codes.Len() > 0 {
		text = codes.String() + text + ansiReset
	}
	return text, cleaned
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case int:
		return t != 0
	case int64:
		return t != 0
	case float64:
		return t != 0
	default:
		return true
	}
}

func (p *Printer) Tag(name string, args ...any) *Printer {
	tag, ok := p.tags[name]
	if !ok {
		panic(fmt.Sprintf("printer: tag %q does not exist", name))
	}
	p.Options.CurrentTag = tag

	if tag.Assert {
		if len(args) == 0 {
			panic(fmt.Sprintf("printer: tag %q requires a message", name))
		}
		if truthy(args[0]) {
			return p
		}
		args = args[1:]
		if len(args) == 0 {
			args = []any{"Assertion failed."}
		}
	}

	result, _ := p.Format(args...)
	lines := strings.Split(result, "\n")
	isNormalText := tag.TextColor != ""

	var out, clean strings.Builder
	for _, line := range lines {
		grp := strings.Repeat("  ", p.group)
		out.WriteString(grp)
		clean.WriteString(grp)

		for _, part := range p.parsed {
			switch part.kind {
			case kindLiteral:
				clean.WriteString(p.CleanSubstitutions(part.text))
				out.WriteString(p.ApplySubstitutions(part.text))
			case kindText:
				t, c := line, line
				if p.Options.AllowTextSubstitutions {
					t = p.ApplySubstitutions(line)
					c = p.CleanSubstitutions(line)
				}
				if isNormalText {
					out.WriteString(p.Color(tag.TextColor, false))
				}
				out.WriteString(t)
				if isNormalText {
					out.WriteString(ansiReset)
				}
				clean.WriteString(c)
				if part.text != "" {
					out.WriteString(p.ApplySubstitutions(part.text))
					clean.WriteString(p.CleanSubstitutions(part.text))
				}
			case kindComponent:
				comp, cleanComp := p.getComponentValue(part.componentName)
				out.WriteString(comp)
				clean.WriteString(cleanComp)
				if part.text != "" {
					out.WriteString(p.ApplySubstitutions(part.text))
					clean.WriteString(p.CleanSubstitutions(part.text))
				}
			}
		}
		out.WriteString(p.Options.End)
		clean.WriteString(p.Options.End)
	}

	p.write(out.String(), clean.String(), tag.Level)
	return p
}

func (p *Printer) write(text, clean string, level LogLevel) {
	for _, s := range p.streams {
		s.fn(text, clean, level, p)
	}
}

func (p *Printer) Print(args ...any) *Printer {
	text, clean := p.Format(args...)
	p.write(text, clean, LevelLog)
	return p
}

func (p *Printer) Println(args ...any) *Printer {
	text, clean := p.Format(args...)
	p.write(text+"\n", clean+"\n", LevelLog)
	return p
}

func (p *Printer) Pass(args ...any) *Printer   { return p.Tag("pass", args...) }
func (p *Printer) Fail(args ...any) *Printer   { return p.Tag("fail", args...) }
func (p *Printer) Error(args ...any) *Printer  { return p.Tag("error", args...) }
func (p *Printer) Warn(args ...any) *Printer   { return p.Tag("warn", args...) }
func (p *Printer) Info(args ...any) *Printer   { return p.Tag("info", args...) }
func (p *Printer) Debug(args ...any) *Printer  { return p.Tag("debug", args...) }
func (p *Printer) Notice(args ...any) *Printer { return p.Tag("notice", args...) }
func (p *Printer) Log(args ...any) *Printer    { return p.Tag("log", args...) }
func (p *Printer) Ready(args ...any) *Printer  { return p.Tag("ready", args...) }

func (p *Printer) Assert(condition bool, args ...any) *Printer {
	return p.Tag("assert", append([]any{condition}, args...)...)
}

func (p *Printer) Create() *Printer {
	np := NewEmpty()
	*np.Options = *p.Options
	np.Options.CurrentTag = nil

	for _, name := range p.componentNames {
		np.components[name] = p.components[name]
		np.componentNames = append(np.componentNames, name)
		np.componentOpts[name] = p.componentOpts[name].clone()
	}
	for _, name := range p.tagKeys {
		np.tags[name] = p.tags[name].clone()
		np.tagKeys = append(np.tagKeys, name)
	}
	np.subs = append([]substitution{}, p.subs...)
	for k, v := range p.palette {
		np.palette[k] = v
	}
	np.parse()
	return np
}

func (p *Printer) Namespace(ns string) *Printer {
	np := p.Create()
	np.Options.NamespaceValue = ns
	return np
}

func (p *Printer) Inline() *Printer {
	if p.Options.End == "" {
		return p
	}
	if p.inlineCache == nil {
		p.inlineCache = p.Create()
		p.inlineCache.Options.End = ""
	}
	return p.inlineCache
}

func (p *Printer) UsePalette(palette map[string]RGB) *Printer {
	p.palette = make(map[string]RGB, len(palette))
	for k, v := range palette {
		p.palette[k] = v
	}
	return p
}

func (p *Printer) Backspace(count int) *Printer {
	text := fmt.Sprintf("\x1b[%dD%s\x1b[%dC", count, strings.Repeat(" ", count), count)
	p.write(text, "", LevelLog)
	return p
}

func (p *Printer) CursorUp(count int) *Printer { return p.cursorMove(count, "A") }

func (p *Printer) CursorDown(count int) *Printer { return p.cursorMove(count, "B") }

func (p *Printer) CursorRight(count int) *Printer { return p.cursorMove(count, "C") }

func (p *Printer) CursorLeft(count int) *Printer { return p.cursorMove(count, "D") }

func (p *Printer) cursorMove(count int, dir string) *Printer {
	p.write(fmt.Sprintf("\x1b[%d%s", count, dir), "", LevelLog)
	return p
}

func (p *Printer) Clear() *Printer {
	p.write("\x1b[2J\x1b[0;0H", "", LevelLog)
	return p
}

func (p *Printer) SetStdin(r io.Reader) *Printer {
	p.stdin = r
	p.stdinReader = nil
	return p
}
