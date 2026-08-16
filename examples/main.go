package main

import (
	"fmt"
	"time"

	printer "github.com/ayd1ndemirci/fancy-printer-go/printer"
)

func main() {
	p := printer.New()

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
	p.Pass("This worked as well!")

	// custom tag
	p.AddTag("test", printer.Tag{
		Text:       "HEY!",
		Background: "#bb7373",
		TextColor:  "#ffff00",
		Level:      printer.LevelLog,
	})
	p.Tag("test", "Hello, world!")

	// custom component
	p.AddCallbackComponent("2plus2", func() any { return 2 + 2 })
	p.Options.Format = "$date $time $tag $2plus2 $text"
	p.SyncFormat()
	p.Info("2+2 is right there in the format")

	p.Options.Format = "$namespace$date $time $tag $text"
	p.SyncFormat()

	// namespace
	p.Namespace("My namespace").Info("scoped message")

	// substitutions
	p.Log("Hello, %s!", "world")
	p.Log("Hello, %d!", 12.34)
	p.Log("Hello, %f!", 12.34)
	p.Log("Object: %o", map[string]any{"a": 1, "b": "two"})
	p.Log("Hello, %cthis is red!%c and now it's blue!", "color: red", "color: blue")

	// fast styling
	p.Options.AllowTextSubstitutions = true
	p.Info("&aThis is light green &cThis is light red &lbold &rreset &tback to tag color")
	p.AddStyle("&h", "color: red; background: yellow")
	p.Info("my own styling starts &hnow!")
	p.Options.AllowTextSubstitutions = false

	// print/println, backspace
	p.Print("Hello! You!")
	p.Backspace(5)
	fmt.Println()

	// inline preset
	p.Inline().Log("Hello, ")
	p.Inline().Print("world!\n")

	// file logging
	p.AddFile("./demo.log")
	p.Info("this goes to demo.log too")
	p.RemoveFile("./demo.log")

	periodic := p.Create()
	periodic.MakeLoggerFile(printer.PeriodicLoggerOptions{Folder: "./logs"})
	periodic.Info("periodic log file")

	hashed := p.Create()
	hashed.MakeHashedLoggerFile(printer.HashedLoggerOptions{Folder: "./logs"})
	hashed.Info("hashed log file")

	// palette
	p.Create().UsePalette(printer.ColorPalettes["JetBrains"]).Info("JetBrains palette")

	// brackets preset
	b := printer.Brackets()
	b.Pass("Passed!")
	b.Fail("Failed!")
	b.Info("This is a message!")
	b.Assert(5%2 == 0, "5 is not divisible by 2!")

	// uptime
	up := p.Create()
	up.Options.Format = "$uptime $tag $text"
	up.SyncFormat()
	up.Info("just started")
	time.Sleep(50 * time.Millisecond)
	up.Info("a bit later")

	// readline
	answer, ok := p.Readline("> ")
	if !ok {
		fmt.Println("no input")
	} else {
		fmt.Println("got:", answer)
	}
}