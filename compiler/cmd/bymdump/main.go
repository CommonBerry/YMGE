package main

import (
	"fmt"
	"os"
	"strings"

	"ymge/internal/bym"
	"ymge/internal/version"
)

type options struct {
	input   string
	output  string
	check   bool
	version bool
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		if err == errHelp {
			usage(os.Stdout)
			return
		}
		fmt.Fprintf(os.Stderr, "bymdump: %v\n", err)
		usage(os.Stderr)
		os.Exit(1)
	}
	if opts.version {
		fmt.Printf("bymdump %s\n", version.Version)
		return
	}

	data, err := os.ReadFile(opts.input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bymdump: %v\n", err)
		os.Exit(2)
	}

	src, err := bym.Disassemble(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bymdump: %s: %v\n", opts.input, err)
		os.Exit(2)
	}
	if opts.check {
		return
	}

	if opts.output == "" || opts.output == "-" {
		if _, err := os.Stdout.WriteString(src); err != nil {
			fmt.Fprintf(os.Stderr, "bymdump: %v\n", err)
			os.Exit(3)
		}
		return
	}

	if err := os.WriteFile(opts.output, []byte(src), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "bymdump: %v\n", err)
		os.Exit(3)
	}
}

var errHelp = fmt.Errorf("help requested")

func parseArgs(args []string) (options, error) {
	var opts options
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		case arg == "-h" || arg == "--help" || arg == "-help":
			return opts, errHelp
		case arg == "--version" || arg == "-version":
			opts.version = true
		case arg == "--check" || arg == "-check":
			opts.check = true
		case arg == "-o" || arg == "--output":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s requires a path", arg)
			}
			i++
			opts.output = args[i]
		case strings.HasPrefix(arg, "--output="):
			opts.output = strings.TrimPrefix(arg, "--output=")
		case strings.HasPrefix(arg, "-o="):
			opts.output = strings.TrimPrefix(arg, "-o=")
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if opts.version {
		return opts, nil
	}
	if len(positional) != 1 {
		return opts, fmt.Errorf("expected exactly one input file")
	}
	opts.input = positional[0]
	return opts, nil
}

func usage(w *os.File) {
	fmt.Fprint(w, `Usage: bymdump [flags] <file.bym>

Flags:
  -o, --output PATH   output .ymas file (default: stdout; "-" = stdout)
      --check         validate the .bym only
      --version       print version and exit
  -h, --help          show this help
`)
}
