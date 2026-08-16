package printer

type Options map[string]any

func (o Options) str(key, def string) string {
	if v, ok := o[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return def
}

func (o Options) boolean(key string, def bool) bool {
	if v, ok := o[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func (o Options) integer(key string, def int) int {
	if v, ok := o[key]; ok {
		if i, ok := v.(int); ok {
			return i
		}
	}
	return def
}

func (o Options) clone() Options {
	c := make(Options, len(o))
	for k, v := range o {
		c[k] = v
	}
	return c
}

type Component interface {
	DefaultOptions() Options

	Get(opts Options, p *Printer) string
}

type CallbackComponent struct {
	Fn func() any
}

func (c *CallbackComponent) DefaultOptions() Options { return Options{} }

func (c *CallbackComponent) Get(_ Options, p *Printer) string {
	return p.Inspect(c.Fn())
}
