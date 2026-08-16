package printer

func boolPtr(b bool) *bool { return &b }
func intPtr(i int) *int    { return &i }

func New() *Printer {
	p := NewEmpty()

	p.AddTag("pass", Tag{Text: "PASS", Background: "greenBright", TextColor: "greenBright", Level: LevelLog}).
		AddTag("fail", Tag{Text: "FAIL", Background: "redBright", TextColor: "redBright", Level: LevelError}).
		AddTag("error", Tag{Text: "ERR!", Background: "red", TextColor: "red", Level: LevelError}).
		AddTag("warn", Tag{Text: "WARN", Background: "yellow", TextColor: "yellow", Level: LevelWarn}).
		AddTag("info", Tag{Text: "INFO", Background: "blue", TextColor: "blue", Level: LevelInfo}).
		AddTag("debug", Tag{Text: "DEBUG", Background: "gray", TextColor: "gray", Level: LevelDebug}).
		AddTag("notice", Tag{Text: "NOTICE", Background: "cyan", TextColor: "cyan", Level: LevelLog}).
		AddTag("log", Tag{Text: "LOG", Background: "white", TextColor: "white", Level: LevelLog}).
		AddTag("ready", Tag{Text: "READY", Background: "magenta", TextColor: "magenta", Level: LevelLog}).
		AddTag("assert", Tag{Text: "ASSERT", Background: "gray", TextColor: "gray", Assert: true, Level: LevelLog})

	p.AddComponent("tag", tagComponent{}).
		AddComponent("date", dateComponent{}).
		AddComponent("time", timeComponent{}).
		AddComponent("uptime", uptimeComponent{}).
		AddComponent("filename", filenameComponent{}).
		AddComponent("function", functionComponent{}).
		AddComponent("line", lineComponent{}).
		AddComponent("column", columnComponent{}).
		AddComponent("namespace", namespaceComponent{})

	p.UsePalette(ColorPalettes["JetBrains"])
	p.AddDefaultSubstitutions("&")

	return p
}

func Brackets() *Printer {
	p := New()
	p.UsePalette(map[string]RGB{})

	p.Component("tag")["bold"] = true
	p.Component("tag")["padding"] = 0
	p.Component("tag")["color"] = ""
	p.Component("tag")["background"] = ""

	p.Component("date")["background"] = ""
	p.Component("date")["padding"] = 0

	p.Component("time")["background"] = ""
	p.Component("time")["padding"] = 0

	p.Component("namespace")["padding"] = 0
	p.Component("namespace")["color"] = ""
	p.Component("namespace")["background"] = ""
	p.Component("namespace")["after"] = "&t] | "
	p.Component("namespace")["before"] = "["

	p.Options.Format = "&t$namespace&t[$date&t] | [&t$time&t] [&t$tag&t] > $text"
	p.SyncFormat()

	for _, name := range p.GetTags() {
		tag := p.GetTag(name)
		tag.Background = ""
		tag.Padding = intPtr(0)
	}

	return p
}
