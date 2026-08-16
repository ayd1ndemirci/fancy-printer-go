# fancy-printer-go

A fancy logger for Go with a lot of customization — colors, tags, components, file logging, and more. A Go port of [fancy-printer](https://github.com/OguzhanUmutlu/fancy-printer).

![Default tags](./screenshots/tags.png)

## Installation

```bash
go get github.com/ayd1ndemirci/fancy-printer-go
```

## Usage

### Creating a printer

```go
import printer "github.com/ayd1ndemirci/fancy-printer-go/printer"

p := printer.New()
p.Info("Hello, world!")
```

### Default tags

```go
p.Pass("Passed!")
p.Fail("Failed!")
p.Error("An error occurred!")
p.Warn("Something might go wrong!")
p.Info("This is a message!")
p.Debug("Check the line 5!")
p.Notice("Attention please!")
p.Log("An original log!")
p.Ready("I am ready!")
p.Assert(5%2 == 0, "5 is not divisible by 2!")

p.Tag("pass", "This worked as well!")
```

### Creating tags

```go
p.AddTag("test", printer.Tag{
    Text:       "HEY!",
    Background: "#bb7373",
    TextColor:  "#ffff00",
})
p.Tag("test", "Hello, world!")
```

Other tag helpers: `RemoveTag`, `GetTags`, `GetTag`, `HasTag`.

### Format, components, and the component symbol

The default format is `$namespace$date $time $tag $text`. You can change it, add your own components, and even change the symbol used to reference them.

```go
p.Options.Format = "$date $time $tag $2plus2 $text"
p.AddCallbackComponent("2plus2", func() any {
    return 2 + 2
})
p.SyncFormat() // re-parse after changing Format or ComponentSymbol
p.Info("Hello, world!")

p.Options.ComponentSymbol = "!"
p.Options.Format = "!date !time !tag !text"
p.SyncFormat()
p.Info("Hello, world!")
```

Custom components implement:

```go
type Component interface {
    DefaultOptions() Options
    Get(opts Options, p *Printer) string
}
```

Built-in components: `tag`, `date`, `time`, `uptime`, `filename`, `function`, `line`, `column`, `namespace`.

Component options are accessed through `p.Component(name)`, which returns the raw `Options` map:

```go
p.Component("date")["month"] = "long"
p.Component("time")["hour12"] = true
```

### Namespaces

```go
scoped := p.Namespace("My namespace")
scoped.Info("This is a message!")
```

### File logging

```go
p.AddFile("./myFile.txt")
p.RemoveFile("./myFile.txt")
```

Periodic log files:

```go
p.MakeLoggerFile(printer.PeriodicLoggerOptions{
    Folder: "./myFolder/", // default: ./logs
    Format: "my log $DD-$MM-$YYYY.txt",
    Month:  "long",
    Day:    "long",
})
```

Hashed log files:

```go
p.MakeHashedLoggerFile(printer.HashedLoggerOptions{
    Folder: "./myFolder/", // default: ./logs
    Radix:  16,
    Divide: 3,
    Format: "my log $t.txt",
})
```

### Substitutions

```go
p.Log("Hello, %s!", "world")     // string
p.Log("Hello, %d!", 12.34)       // integer
p.Log("Hello, %f!", 12.34)       // float
p.Log("Object: %o", myStruct)    // inspected value
p.Log("Hello, %cthis is red!%c and now it's blue!", "color: red", "color: blue")
```

`%c` takes a CSS-like style string: `color`, `background`, `font-weight`, `text-decoration`, `font-style`.

### Fast styling

Disabled by default — enable it first:

```go
p.Options.AllowTextSubstitutions = true

p.Info(
    "&0This is black",
    "&1This is blue",
    "&aThis is light green",
    "&cThis is light red",
    "&lThis is bold",
    "&mThis is strike-through",
    "&nThis is underlined",
    "&oThis is italic",
    "&rThis resets styling",
    "&tBack to the tag's text color",
)

p.AddStyle("&h", "color: red; background: yellow")
p.Info("my own styling starts &hnow!")
```

### Colors

Any color field (`Tag.Background`, `Tag.TextColor`, `%c` styles, etc.) accepts:

- Hex: `#ff0000`, `#f00`
- `rgb(255, 0, 0)` / `rgba(255, 0, 0, 1)`
- `hsl(0, 100%, 50%)` / `hsla(...)`
- `hsv(0, 100%, 100%)` / `hsva(...)`
- ANSI names: `red`, `blueBright`, `gray`, etc.
- CSS-ish names: `orange`, `gold`, `pink`, `crimson`, ...
- A key from the active palette (see below)

### Palettes

```go
p.UsePalette(printer.ColorPalettes["JetBrains"])
```

### Utilities

```go
p.Print("Hello, world!")   // no line break
p.Println("Hello, world!") // with line break

p.Backspace(5)
p.CursorUp(1)
p.CursorDown(1)
p.CursorLeft(1)
p.CursorRight(1)
p.Clear()

answer, ok := p.Readline("> ")
if !ok {
    // EOF / no input
}
```

### Presets

Inline — no trailing newline:

```go
p.Inline().Log("Hello, ")
p.Inline().Print("world!")
```

Brackets — `[TAG] text` instead of colored boxes:

```go
b := printer.Brackets()
b.Pass("Passed!")
b.Fail("Failed!")
```

## Options reference

| Field                    | Default                            | Description                                    |
| ------------------------ | ----------------------------------- | ----------------------------------------------- |
| `Format`                 | `"$namespace$date $time $tag $text"` | The log line format.                            |
| `ComponentSymbol`        | `"$"`                                | Symbol used to reference components in `Format`.|
| `NamespaceValue`         | `""`                                  | Current namespace value.                        |
| `AllowSubstitutions`     | `true`                                | Enables `%s %d %f %c ...` substitutions.        |
| `AllowTextSubstitutions` | `false`                               | Enables `&`-style fast styling in log text.     |
| `End`                    | `"\n"`                                | Line ending.                                    |
| `Sep`                    | `" "`                                 | Separator between logged arguments.             |
| `ObjectDepth`            | `2`                                    | Depth for inspecting structs/maps/slices.       |

Call `p.SyncFormat()` after changing `Format` or `ComponentSymbol` directly.

## Example

See [`examples/basic`](./examples/main.go) for a runnable demo covering every feature above:

```bash
go run ./examples/basic
```