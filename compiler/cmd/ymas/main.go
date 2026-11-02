package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ymge/internal/version"
	"ymge/internal/ymas"
)

type options struct {
	input   string
	output  string
	dump    bool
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
		fmt.Fprintf(os.Stderr, "ymas: %v\n", err)
		usage(os.Stderr)
		os.Exit(1)
	}
	if opts.version {
		fmt.Printf("ymas %s\n", version.Version)
		return
	}

	src, err := os.ReadFile(opts.input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ymas: %v\n", err)
		os.Exit(2)
	}

	prog, err := ymas.Parse(src)
	if err != nil {
		printSourceErr(opts.input, err)
		os.Exit(2)
	}
	file, err := ymas.Assemble(prog)
	if err != nil {
		printSourceErr(opts.input, err)
		os.Exit(2)
	}
	data, err := file.Encode()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ymas: %s: %v\n", opts.input, err)
		os.Exit(3)
	}

	if opts.check {
		return
	}
	if opts.dump {
		dump(os.Stdout, data)
		return
	}

	out := opts.output
	if out == "" {
		out = strings.TrimSuffix(opts.input, filepath.Ext(opts.input)) + ".bym"
	}
	if out == "-" {
		if _, err := os.Stdout.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "ymas: %v\n", err)
			os.Exit(3)
		}
		return
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "ymas: %v\n", err)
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
		case arg == "--dump" || arg == "-dump":
			opts.dump = true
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
	fmt.Fprint(w, `Usage: ymas [flags] <file.ymas>

Flags:
  -o, --output PATH   output file (default: input with .bym; "-" = stdout)
      --check         parse and validate only
      --dump          print a bytecode summary instead of writing
      --version       print version and exit
  -h, --help          show this help
`)
}

func printSourceErr(path string, err error) {
	if diag, ok := err.(*ymas.Error); ok {
		if diag.Pos.Line > 0 {
			fmt.Fprintf(os.Stderr, "%s:%s\n", path, diag.Error())
			return
		}
	}
	fmt.Fprintf(os.Stderr, "ymas: %s: %v\n", path, err)
}

func dump(w *os.File, data []byte) {
	fmt.Fprintf(w, "; bym1 file_size=%d code_size=%d\n", len(data), len(data)-36-32*int(data[10]))
	fmt.Fprintf(w, ".bpm %d\n", uint16(data[8])|uint16(data[9])<<8)
	fmt.Fprintf(w, ".ticks_per_beat %d\n", data[7])
	fmt.Fprintf(w, ".channels %d\n", data[6])
	fmt.Fprintf(w, ".loop %s\n", map[bool]string{true: "on", false: "off"}[data[5]&1 != 0])
	fmt.Fprintf(w, ".presets %d\n", data[10])
	for offset := 36 + 32*int(data[10]); offset < len(data); offset += 16 {
		end := offset + 16
		if end > len(data) {
			end = len(data)
		}
		fmt.Fprintf(w, "%04X:", offset)
		for _, b := range data[offset:end] {
			fmt.Fprintf(w, " %02X", b)
		}
		fmt.Fprintln(w)
	}
}
