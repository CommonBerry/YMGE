package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ymge/internal/version"
	"ymge/internal/ymas"
	"ymge/internal/ymgl"
)

type options struct {
	input   string
	output  string
	bym     bool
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
		fmt.Fprintf(os.Stderr, "ymglc: %v\n", err)
		usage(os.Stderr)
		os.Exit(1)
	}
	if opts.version {
		fmt.Printf("ymglc %s\n", version.Version)
		return
	}

	src, err := os.ReadFile(opts.input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ymglc: %v\n", err)
		os.Exit(2)
	}

	asm, err := ymgl.Compile(src)
	if err != nil {
		printSourceErr(opts.input, err)
		os.Exit(2)
	}

	if opts.check {
		return
	}
	if opts.dump && !opts.bym {
		os.Stdout.Write(asm)
		return
	}

	data := asm
	if opts.bym {
		data, err = assemble(asm)
		if err != nil {
			printSourceErr(opts.input, err)
			os.Exit(3)
		}
		if opts.dump {
			dump(os.Stdout, data)
			return
		}
	}

	out := opts.output
	if out == "" {
		ext := ".ymas"
		if opts.bym {
			ext = ".bym"
		}
		out = strings.TrimSuffix(opts.input, filepath.Ext(opts.input)) + ext
	}
	if out == "-" {
		if _, err := os.Stdout.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "ymglc: %v\n", err)
			os.Exit(3)
		}
		return
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "ymglc: %v\n", err)
		os.Exit(3)
	}
}

// assemble compiles the generated .ymas in-process. ymglc never encodes
// bytecode itself: the assembler remains the single .bym encoder.
func assemble(src []byte) ([]byte, error) {
	prog, err := ymas.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("generated .ymas is invalid: %w", err)
	}
	file, err := ymas.Assemble(prog)
	if err != nil {
		return nil, fmt.Errorf("generated .ymas is invalid: %w", err)
	}
	return file.Encode()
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
		case arg == "--bym" || arg == "-bym":
			opts.bym = true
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
	fmt.Fprint(w, `Usage: ymglc [flags] <file.ymgl>

Flags:
  -o, --output PATH   output file (default: input with .ymas; "-" = stdout)
      --bym           also assemble to .bym in-process
      --check         parse and validate only
      --dump          print the generated .ymas (or .bym summary with --bym)
      --version       print version and exit
  -h, --help          show this help
`)
}

func printSourceErr(path string, err error) {
	if diag, ok := err.(*ymgl.Error); ok {
		if diag.Pos.Line > 0 {
			fmt.Fprintf(os.Stderr, "%s:%s\n", path, diag.Error())
			return
		}
	}
	fmt.Fprintf(os.Stderr, "ymglc: %s: %v\n", path, err)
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
