package proofgate

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Option is one argparse option of the proof commands: a single-value option
// (required or not) or a store_true flag.
type Option struct {
	Flag     string
	Required bool
	Switch   bool
}

func (o Option) dest() string { return strings.ReplaceAll(strings.TrimPrefix(o.Flag, "--"), "-", "_") }

func (o Option) metavar() string { return strings.ToUpper(o.dest()) }

// ArgError is argparse's parser.error: usage, then "prog: error: msg", exit 2.
type ArgError struct{ Msg string }

func (e *ArgError) Error() string { return e.Msg }

// Help is -h/--help: print the help and exit 0.
type Help struct{}

func (Help) Error() string { return "help" }

var negativeNumber = regexp.MustCompile(`^-\d+$|^-\d*\.\d+$`)

// Parse reproduces argparse.ArgumentParser.parse_args for long options (exact,
// "--opt=value" and unique-prefix forms), "--", missing values, missing required
// options and unrecognized arguments. Values maps dest to value; flags set to
// true are present with value "true". Combined short flags are outside it.
func Parse(args []string, options []Option) (map[string]string, error) {
	all := []string{"-h", "--help"}
	byFlag := map[string]Option{}
	for _, o := range options {
		all = append(all, o.Flag)
		byFlag[o.Flag] = o
	}
	type item struct {
		kind     byte // 'O' option, 'A' value, '-' "--"
		flag     string
		explicit *string
		raw      string
	}
	classify := func(arg string, after bool) (item, error) {
		if after || arg == "" || arg[0] != '-' || len(arg) == 1 {
			return item{kind: 'A', raw: arg}, nil
		}
		if arg == "--" {
			return item{kind: '-', raw: arg}, nil
		}
		for _, f := range all {
			if arg == f {
				return item{kind: 'O', flag: f, raw: arg}, nil
			}
		}
		prefix, value, hasValue := strings.Cut(arg, "=")
		var matches []string
		if strings.HasPrefix(arg, "--") {
			for _, f := range all {
				if f == prefix {
					matches = []string{f}
					break
				}
				if strings.HasPrefix(f, prefix) && strings.HasPrefix(f, "--") {
					matches = append(matches, f)
				}
			}
		} else if prefix == "-h" {
			matches = []string{"-h"}
		}
		if len(matches) > 1 {
			return item{}, &ArgError{fmt.Sprintf("ambiguous option: %s could match %s", prefix, strings.Join(matches, ", "))}
		}
		if len(matches) == 1 {
			it := item{kind: 'O', flag: matches[0], raw: arg}
			if hasValue {
				it.explicit = &value
			}
			return it, nil
		}
		if negativeNumber.MatchString(arg) || strings.Contains(arg, " ") {
			return item{kind: 'A', raw: arg}, nil
		}
		return item{kind: 'O', raw: arg}, nil
	}
	var items []item
	after := false
	for _, arg := range args {
		it, err := classify(arg, after)
		if err != nil {
			return nil, err
		}
		if it.kind == '-' {
			after = true
		}
		items = append(items, it)
	}
	values := map[string]string{}
	var extras []string
	seenDashes := false
	for i := 0; i < len(items); i++ {
		it := items[i]
		switch it.kind {
		case '-':
			if !seenDashes {
				seenDashes = true
				continue
			}
			extras = append(extras, it.raw)
		case 'A':
			extras = append(extras, it.raw)
		case 'O':
			if it.flag == "" {
				extras = append(extras, it.raw)
				continue
			}
			if it.flag == "-h" || it.flag == "--help" {
				if it.explicit != nil {
					return nil, &ArgError{fmt.Sprintf("argument -h/--help: ignored explicit argument %s", repr(*it.explicit))}
				}
				return nil, Help{}
			}
			o := byFlag[it.flag]
			if o.Switch {
				if it.explicit != nil {
					return nil, &ArgError{fmt.Sprintf("argument %s: ignored explicit argument %s", o.Flag, repr(*it.explicit))}
				}
				values[o.dest()] = "true"
				continue
			}
			if it.explicit != nil {
				values[o.dest()] = *it.explicit
				continue
			}
			if i+1 >= len(items) || items[i+1].kind != 'A' {
				return nil, &ArgError{fmt.Sprintf("argument %s: expected one argument", o.Flag)}
			}
			i++
			values[o.dest()] = items[i].raw
		}
	}
	var missing []string
	for _, o := range options {
		if _, ok := values[o.dest()]; o.Required && !ok {
			missing = append(missing, o.Flag)
		}
	}
	if len(missing) > 0 {
		return nil, &ArgError{"the following arguments are required: " + strings.Join(missing, ", ")}
	}
	if len(extras) > 0 {
		return nil, &ArgError{"unrecognized arguments: " + strings.Join(extras, " ")}
	}
	return values, nil
}

func repr(s string) string {
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

// Usage is argparse's usage line for prog, wrapped at the default width.
func Usage(prog string, options []Option) string {
	parts := []string{"[-h]"}
	for _, o := range options {
		part := o.Flag
		if !o.Switch {
			part += " " + o.metavar()
		}
		if !o.Required {
			part = "[" + part + "]"
		}
		parts = append(parts, part)
	}
	head := "usage: " + prog + " "
	line := head
	var lines []string
	indent := strings.Repeat(" ", len(head))
	for i, part := range parts {
		if i > 0 && len(line)+1+len(part) > 78 {
			lines = append(lines, strings.TrimRight(line, " "))
			line = indent + part
			continue
		}
		if i > 0 {
			line += " "
		}
		line += part
	}
	return strings.Join(append(lines, line), "\n") + "\n"
}

// Fail reports err as argparse would and returns the exit status (2, or 0 for help).
func Fail(prog, description string, options []Option, err error) int {
	if _, ok := err.(Help); ok {
		fmt.Fprint(os.Stdout, Usage(prog, options))
		if description != "" {
			fmt.Fprint(os.Stdout, "\n"+description+"\n")
		}
		// argparse puts help text at min(longest invocation + 4, 24).
		width := len("-h, --help")
		for _, o := range options {
			n := len(o.Flag)
			if !o.Switch {
				n += 1 + len(o.metavar())
			}
			width = max(width, n)
		}
		column := min(width+4, 24)
		fmt.Fprint(os.Stdout, "\noptions:\n  -h, --help"+strings.Repeat(" ", column-2-len("-h, --help"))+"show this help message and exit\n")
		for _, o := range options {
			line := "  " + o.Flag
			if !o.Switch {
				line += " " + o.metavar()
			}
			fmt.Fprintln(os.Stdout, line)
		}
		return 0
	}
	fmt.Fprint(os.Stderr, Usage(prog, options))
	fmt.Fprintf(os.Stderr, "%s: error: %s\n", prog, err.(*ArgError).Msg)
	return 2
}
