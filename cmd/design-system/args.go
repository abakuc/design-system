package main

import (
	"fmt"
	"regexp"
	"strings"
)

// argOption is one argparse option that takes exactly one value and is required.
type argOption struct {
	flag, dest, metavar string
}

// argparseError is argparse's parser.error: usage plus "prog: error: msg", exit 2.
type argparseError struct{ msg string }

func (e *argparseError) Error() string { return e.msg }

// helpRequested is argparse's -h/--help: print help and exit 0.
type helpRequested struct{}

func (helpRequested) Error() string { return "help" }

var negativeNumber = regexp.MustCompile(`^-\d+$|^-\d*\.\d+$`)

// parseArgs reproduces argparse.ArgumentParser.parse_args for a parser whose only
// arguments are required single-value long options (plus -h/--help), with
// allow_abbrev: exact, "--opt=value" and unique-prefix forms, "--", unknown options
// and extra strings reported as unrecognized arguments, missing values and missing
// required options. Combined short flags such as -hx are outside this emulation.
func parseArgs(args []string, options []argOption) (map[string]string, error) {
	all := append([]string{"-h", "--help"}, func() []string {
		var f []string
		for _, o := range options {
			f = append(f, o.flag)
		}
		return f
	}()...)
	byFlag := map[string]*argOption{}
	for i := range options {
		byFlag[options[i].flag] = &options[i]
	}
	type parsed struct {
		kind     byte // 'O' option, 'A' value, '-' for "--"
		flag     string
		explicit *string
		raw      string
	}
	classify := func(arg string, afterDashes bool) (parsed, error) {
		if afterDashes || arg == "" || arg[0] != '-' {
			return parsed{kind: 'A', raw: arg}, nil
		}
		if arg == "--" {
			return parsed{kind: '-', raw: arg}, nil
		}
		for _, f := range all {
			if arg == f {
				return parsed{kind: 'O', flag: f, raw: arg}, nil
			}
		}
		if len(arg) == 1 {
			return parsed{kind: 'A', raw: arg}, nil
		}
		prefix, value, hasValue := strings.Cut(arg, "=")
		var matches []string
		if strings.HasPrefix(arg, "--") {
			for _, f := range all {
				if strings.HasPrefix(f, prefix) {
					matches = append(matches, f)
				}
			}
		} else if prefix == "-h" {
			matches = []string{"-h"}
		}
		if len(matches) > 1 {
			return parsed{}, &argparseError{fmt.Sprintf("ambiguous option: %s could match %s", prefix, strings.Join(matches, ", "))}
		}
		if len(matches) == 1 {
			p := parsed{kind: 'O', flag: matches[0], raw: arg}
			if hasValue {
				p.explicit = &value
			}
			return p, nil
		}
		if negativeNumber.MatchString(arg) || strings.Contains(arg, " ") {
			return parsed{kind: 'A', raw: arg}, nil
		}
		return parsed{kind: 'O', raw: arg}, nil
	}
	var items []parsed
	dashes := false
	for _, arg := range args {
		p, err := classify(arg, dashes)
		if err != nil {
			return nil, err
		}
		if p.kind == '-' && !dashes {
			dashes = true
		}
		items = append(items, p)
	}
	values := map[string]string{}
	var extras []string
	seenDashes := false
	for i := 0; i < len(items); i++ {
		p := items[i]
		switch p.kind {
		case '-':
			if !seenDashes {
				seenDashes = true
				continue
			}
			extras = append(extras, p.raw)
		case 'A':
			extras = append(extras, p.raw)
		case 'O':
			if p.flag == "" {
				extras = append(extras, p.raw)
				continue
			}
			if p.flag == "-h" || p.flag == "--help" {
				if p.explicit != nil {
					return nil, &argparseError{fmt.Sprintf("argument -h/--help: ignored explicit argument %s", pyRepr(*p.explicit))}
				}
				return nil, helpRequested{}
			}
			o := byFlag[p.flag]
			if p.explicit != nil {
				values[o.dest] = *p.explicit
				continue
			}
			if i+1 >= len(items) || items[i+1].kind != 'A' {
				return nil, &argparseError{fmt.Sprintf("argument %s: expected one argument", o.flag)}
			}
			i++
			values[o.dest] = items[i].raw
		}
	}
	var missing []string
	for _, o := range options {
		if _, ok := values[o.dest]; !ok {
			missing = append(missing, o.flag)
		}
	}
	if len(missing) > 0 {
		return nil, &argparseError{"the following arguments are required: " + strings.Join(missing, ", ")}
	}
	if len(extras) > 0 {
		return nil, &argparseError{"unrecognized arguments: " + strings.Join(extras, " ")}
	}
	return values, nil
}

func pyRepr(s string) string {
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

// usage renders argparse's usage line for prog, wrapped as argparse wraps it at
// the default 80-column width.
func usage(prog string, options []argOption) string {
	parts := []string{"[-h]"}
	for _, o := range options {
		parts = append(parts, o.flag+" "+o.metavar)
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
	lines = append(lines, line)
	return strings.Join(lines, "\n") + "\n"
}

func help(prog string, options []argOption) string {
	var b strings.Builder
	b.WriteString(usage(prog, options))
	b.WriteString("\noptions:\n  -h, --help            show this help message and exit\n")
	for _, o := range options {
		b.WriteString("  " + o.flag + " " + o.metavar + "\n")
	}
	return b.String()
}
