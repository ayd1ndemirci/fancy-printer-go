package printer

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func (p *Printer) Readline(question string) (line string, ok bool) {
	fmt.Fprint(p.Stdout, question)
	if p.stdinReader == nil {
		p.stdinReader = bufio.NewReader(p.stdin)
	}
	text, err := p.stdinReader.ReadString('\n')
	if err != nil && text == "" {
		if err == io.EOF {
			return "", false
		}
		return "", false
	}
	return strings.TrimRight(text, "\r\n"), true
}
