package printer

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

func (p *Printer) Inspect(value any) string {
	return p.inspect(value, map[uintptr]bool{}, p.Options.ObjectDepth)
}

func (p *Printer) inspect(value any, seen map[uintptr]bool, depth int) string {
	if value == nil {
		return "null"
	}
	switch v := value.(type) {
	case string:
		return strconv.Quote(v)
	case bool:
		return strconv.FormatBool(v)
	case error:
		return v.Error()
	}

	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%v", value)
	case reflect.Func:
		name := runtimeFuncName(rv)
		return "[Function: " + name + "]"
	case reflect.Ptr, reflect.Interface:
		if rv.IsNil() {
			return "null"
		}
		return p.inspect(rv.Elem().Interface(), seen, depth)
	case reflect.Slice, reflect.Array:
		return p.inspectSlice(rv, seen, depth)
	case reflect.Map:
		return p.inspectMap(rv, seen, depth)
	case reflect.Struct:
		return p.inspectStruct(rv, seen, depth)
	default:
		return fmt.Sprintf("%v", value)
	}
}

func runtimeFuncName(rv reflect.Value) string {
	return "anonymous"
}

func ptrKey(rv reflect.Value) (uintptr, bool) {
	switch rv.Kind() {
	case reflect.Slice, reflect.Map, reflect.Ptr:
		if rv.Pointer() != 0 {
			return rv.Pointer(), true
		}
	}
	return 0, false
}

func (p *Printer) inspectSlice(rv reflect.Value, seen map[uintptr]bool, depth int) string {
	if key, ok := ptrKey(rv); ok {
		if seen[key] {
			return "[Circular]"
		}
		seen = withKey(seen, key)
	}
	n := rv.Len()
	if n == 0 {
		return "[]"
	}
	if depth <= 0 {
		return "[Array]"
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = p.inspect(rv.Index(i).Interface(), seen, depth-1)
	}
	return "[ " + strings.Join(parts, ", ") + " ]"
}

func (p *Printer) inspectMap(rv reflect.Value, seen map[uintptr]bool, depth int) string {
	if key, ok := ptrKey(rv); ok {
		if seen[key] {
			return "[Circular]"
		}
		seen = withKey(seen, key)
	}
	keys := rv.MapKeys()
	if len(keys) == 0 {
		return "{}"
	}
	if depth <= 0 {
		return "[Object]"
	}
	type kv struct{ k, v string }
	items := make([]kv, 0, len(keys))
	for _, k := range keys {
		items = append(items, kv{
			k: fmt.Sprintf("%v", k.Interface()),
			v: p.inspect(rv.MapIndex(k).Interface(), seen, depth-1),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].k < items[j].k })
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = it.k + ": " + it.v
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func (p *Printer) inspectStruct(rv reflect.Value, seen map[uintptr]bool, depth int) string {
	t := rv.Type()
	n := rv.NumField()
	if n == 0 {
		return "{}"
	}
	if depth <= 0 {
		return "[" + t.Name() + "]"
	}
	var parts []string
	for i := 0; i < n; i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		parts = append(parts, f.Name+": "+p.inspect(rv.Field(i).Interface(), seen, depth-1))
	}
	name := t.Name()
	prefix := ""
	if name != "" {
		prefix = name + " "
	}
	return prefix + "{ " + strings.Join(parts, ", ") + " }"
}

func withKey(seen map[uintptr]bool, key uintptr) map[uintptr]bool {
	next := make(map[uintptr]bool, len(seen)+1)
	for k, v := range seen {
		next[k] = v
	}
	next[key] = true
	return next
}
