// Package terminal formats operator output. Data streams bypass this package.
package terminal

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/term"
)

const (
	Cyan    = "\x1b[38;5;87m"
	Green   = "\x1b[38;5;83m"
	Yellow  = "\x1b[38;5;227m"
	Magenta = "\x1b[38;5;207m"
	Red     = "\x1b[38;5;124m"
	White   = "\x1b[38;5;231m"
	Reset   = "\x1b[0m"
)

type Console struct {
	out         io.Writer
	width       int
	interactive bool
	color       bool
}

func New(w io.Writer) Console {
	c := Console{out: w, width: 80}
	file, ok := w.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return c
	}
	c.interactive = true
	if width, _, err := term.GetSize(int(file.Fd())); err == nil && width > 0 {
		c.width = min(104, max(36, width-1))
	}
	_, disabled := os.LookupEnv("NO_COLOR")
	c.color = !disabled && os.Getenv("TERM") != "dumb"
	return c
}

func (c Console) Interactive() bool { return c.interactive }

// Highlight leaves the caller's data untouched on plain output.
func (c Console) Highlight(value string) string {
	return c.paint(Cyan, value)
}

// Explanation formats the headings in the generated report only on a terminal.
// Files and pipes receive the original Markdown byte for byte.
func (c Console) Explanation(markdown string) string {
	if !c.interactive {
		return markdown
	}
	var output strings.Builder
	for line := range strings.Lines(markdown) {
		line = SingleLine(strings.TrimSuffix(line, "\n"))
		switch {
		case strings.HasPrefix(line, "# "):
			line = c.paint("\x1b[1;36m", line[2:])
		case strings.HasPrefix(line, "## "):
			line = c.paint("\x1b[1m", line[3:])
		case strings.HasPrefix(line, "- "):
			line = c.wrapped("  - ", 4, 4, line[2:])
		default:
			line = c.wrapped("", 0, 0, line)
		}
		output.WriteString(line)
		output.WriteByte('\n')
	}
	return output.String()
}
func (c Console) Color() bool { return c.color }

func (c Console) paint(code, value string) string {
	if c.color {
		return code + value + Reset
	}
	return value
}

// SingleLine prevents terminal controls in addresses, file names and library
// messages from rewriting the display. The recorded evidence is unchanged.
func SingleLine(value string) string {
	var b strings.Builder
	start := 0
	for i, r := range value {
		if !unicode.IsControl(r) && !unicode.Is(unicode.Bidi_Control, r) && r != '\u2028' && r != '\u2029' {
			continue
		}
		b.WriteString(value[start:i])
		quoted := strconv.QuoteRuneToASCII(r)
		b.WriteString(quoted[1 : len(quoted)-1])
		start = i + utf8.RuneLen(r)
	}
	if start == 0 {
		return value
	}
	b.WriteString(value[start:])
	return b.String()
}

func (c Console) Title(name, detail string) {
	_, _ = fmt.Fprintln(c.out, c.paint("\x1b[1;36m", name))
	if detail != "" {
		c.Text(detail)
	}
}

func (c Console) Section(name string) {
	_, _ = fmt.Fprintln(c.out, "\n"+c.paint("\x1b[1m", name))
}

func (c Console) Text(text string) {
	c.wrap("", 0, 0, text)
}

func (c Console) Usage(command string) {
	c.wrap(c.paint("\x1b[1;36m", "Usage")+" - ", 8, 8, command)
}

func (c Console) Row(key, description string) {
	c.row(key, description, 19)
}

func (c Console) row(key, description string, column int) {
	prefix := "  " + c.paint(Cyan, key)
	used := 2 + len(key)
	if used >= column || c.width-column < 32 {
		_, _ = fmt.Fprintln(c.out, prefix)
		c.wrap("    ", 4, 4, description)
		return
	}
	c.wrap(prefix+strings.Repeat(" ", column-used), column, column, description)
}

// Wrap authored prose only. Keep individual command tokens and URLs intact.
func (c Console) wrap(prefix string, used, indent int, text string) {
	_, _ = fmt.Fprintln(c.out, c.wrapped(prefix, used, indent, text))
}

func (c Console) wrapped(prefix string, used, indent int, text string) string {
	var line strings.Builder
	line.WriteString(prefix)
	for i, word := range strings.Fields(text) {
		if i > 0 && used+1+len(word) > c.width {
			line.WriteByte('\n')
			line.WriteString(strings.Repeat(" ", indent))
			used = indent
		} else if i > 0 {
			line.WriteByte(' ')
			used++
		}
		line.WriteString(word)
		used += len(word)
	}
	return line.String()
}

// Options uses the parser's own flag definitions and defaults.
func (c Console) Options(flags *flag.FlagSet, groups ...Group) {
	printed := make(map[string]bool)
	show := func(f *flag.Flag) {
		printed[f.Name] = true
		name, desc := flag.UnquoteUsage(f)
		key := "--" + f.Name
		switch name {
		case "int", "uint":
			name = "N"
		case "string":
			name = "value"
		}
		if name != "" {
			key += " " + strings.ToUpper(name)
		}
		if len(desc) > 0 {
			desc = strings.ToUpper(desc[:1]) + desc[1:]
		}
		switch f.DefValue {
		case "", "false", "0", "0s":
		case "true":
			desc += " (enabled by default, use =false to disable)"
		default:
			desc += " (default " + f.DefValue + ")"
		}
		c.row(key, desc, 31)
	}
	for _, group := range groups {
		c.Section(group.Title)
		for _, name := range strings.Fields(group.Flags) {
			if f := flags.Lookup(name); f != nil && !printed[name] {
				show(f)
			}
		}
	}
	first := true
	flags.VisitAll(func(f *flag.Flag) {
		if printed[f.Name] {
			return
		}
		if first {
			c.Section("Options")
			first = false
		}
		show(f)
	})
}

type Group struct {
	Title string
	Flags string
}

// Parse suppresses the standard parser's full usage dump on invalid input.
func Parse(flags *flag.FlagSet, args []string) error {
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	err := flags.Parse(args)
	if err != nil {
		if name, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: -"); ok {
			return fmt.Errorf("unknown option --%s", name)
		}
		if name, ok := strings.CutPrefix(err.Error(), "flag needs an argument: -"); ok {
			return fmt.Errorf("--%s requires a value", name)
		}
	}
	return err
}

// Timed writes a single live packet summary or lifecycle message.
// Keep redirected output on one line for downstream readers.
func (c Console) Timed(prefix, message string, columns int) {
	message = SingleLine(message)
	if c.interactive && len(message)+columns > c.width {
		if c.width-columns < 32 {
			c.wrap(prefix+"\n  ", 2, 2, message)
		} else {
			c.wrap(prefix+" ", columns, columns, message)
		}
		return
	}
	_, _ = fmt.Fprintln(c.out, prefix+" "+message)
}

// Log writes one complete record, even when other goroutines share the writer.
func Log(w io.Writer, label, format string, args ...any) {
	c := New(w)
	color := Cyan
	switch label {
	case "OK", "READY", "SAVED":
		color = Green
	case "WARN":
		color = Yellow
	case "ERROR":
		color = Red
	}
	prefix := c.paint(color, fmt.Sprintf("%-8s", label)) + "  "
	message := SingleLine(fmt.Sprintf(format, args...))
	if c.interactive && len(message)+10 > c.width && (label == "ERROR" || label == "WARN" || label == "INFO") {
		c.wrap(prefix, 10, 10, message)
		return
	}
	_, _ = fmt.Fprintln(w, prefix+message)
}
