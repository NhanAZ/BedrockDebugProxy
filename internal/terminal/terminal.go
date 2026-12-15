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

// Event keeps each metadata field together when a text inspection spans lines.
func (c Console) Event(sequence string, header, fields []string) error {
	line := c.items(0, 4, "  |  ", append([]string{sequence}, header...))
	if c.color {
		line = c.paint(Cyan, sequence) + strings.TrimPrefix(line, sequence)
	}
	details := c.items(4, 4, "  ", fields)
	_, err := fmt.Fprintf(c.out, "%s\n    %s\n", line, details)
	return err
}

// Keep the label or sequence on the left. Replace a separator with a line
// break only between complete items, including names with embedded spaces.
func (c Console) items(used, indent int, sep string, parts []string) string {
	var b strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		width := utf8.RuneCountInString(part)
		if b.Len() > 0 {
			if used+len(sep)+width > c.width {
				b.WriteByte('\n')
				used = indent
				if used+width > c.width {
					used = max(0, c.width-width)
				}
				b.WriteString(strings.Repeat(" ", used))
			} else {
				b.WriteString(sep)
				used += len(sep)
			}
		}
		b.WriteString(part)
		used += width
	}
	return b.String()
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
			desc += " (enabled by default, use --" + f.Name + "=false to disable)"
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
		return optionError(flags, err)
	}
	return nil
}

// Consume the quoted token before looking up the option. A value can itself
// contain "for flag -" or a quoted string. Keep custom validation details.
func optionError(flags *flag.FlagSet, err error) error {
	value, ok := strings.CutPrefix(err.Error(), "invalid value ")
	if !ok {
		value, ok = strings.CutPrefix(err.Error(), "invalid boolean value ")
		if !ok {
			return err
		}
	}
	quoted, quoteErr := strconv.QuotedPrefix(value)
	if quoteErr != nil {
		return err
	}
	tail := strings.TrimPrefix(value[len(quoted):], " for ")
	name, detail, ok := strings.Cut(strings.TrimPrefix(tail, "flag "), ": ")
	name = strings.TrimPrefix(name, "-")
	f := flags.Lookup(name)
	if !ok || f == nil {
		return err
	}
	if detail == "value out of range" {
		return fmt.Errorf("--%s is out of range", name)
	}
	if detail != "parse error" {
		return fmt.Errorf("invalid --%s - %s", name, detail)
	}
	kind, _ := flag.UnquoteUsage(f)
	switch kind {
	case "":
		return fmt.Errorf("use --%s=true or --%s=false", name, name)
	case "duration":
		return fmt.Errorf("--%s requires a duration such as 30s or 5m", name)
	case "int":
		return fmt.Errorf("--%s requires an integer", name)
	case "uint":
		return fmt.Errorf("--%s requires a nonnegative integer", name)
	}
	return fmt.Errorf("invalid value for --%s", name)
}

// Timed writes a single live packet summary or lifecycle message.
// Keep redirected output on one line for downstream readers.
func (c Console) Timed(prefix, message string, columns int) {
	message = SingleLine(message)
	if c.interactive && len(message)+columns > c.width && c.width-columns < 32 {
		prefix += "\n "
		columns = 2
	}
	c.record(prefix+" ", columns, message, " | ")
}

// Log writes one complete record, even when other goroutines share the writer.
func Log(w io.Writer, label, format string, args ...any) {
	New(w).log(label, format, args...)
}

func (c Console) log(label, format string, args ...any) {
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
	// Preserve paths and URLs, even when they contain spaces.
	if label == "CAPTURE" || label == "VIEWER" || label == "SAVED" || (label == "OUTPUT" && format == "%s") {
		_, _ = fmt.Fprintln(c.out, prefix+message)
		return
	}
	c.record(prefix, 10, message, "  |  ")
}

func (c Console) record(prefix string, columns int, message, sep string) {
	if !c.interactive || len(message)+columns <= c.width {
		_, _ = fmt.Fprintln(c.out, prefix+message)
		return
	}
	if strings.Contains(message, sep) {
		_, _ = fmt.Fprintln(c.out, prefix+c.items(columns, columns, sep, strings.Split(message, sep)))
		return
	}
	c.wrap(prefix, columns, columns, message)
}
