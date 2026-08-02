package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const usageText = `usage: roman <value> [--to roman|int] [--remote URL]

Convert between integers and Roman numerals.

  roman 1987 --to roman        print MCMLXXXVII
  roman MCMLXXXVII --to int    print 1987

Flags:
  --to string      conversion direction, "roman" (default) or "int"
  --remote string  POST the request to this endpoint instead of solving locally
  -h, --help       print this message
`

type options struct {
	value     string
	direction string
	remote    string
}

func parseOptions(args []string) (options, error) {
	opts := options{direction: "roman"}
	seenValue := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--to" || arg == "-to":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--to needs a value")
			}
			i++
			opts.direction = strings.ToLower(args[i])
		case strings.HasPrefix(arg, "--to="):
			opts.direction = strings.ToLower(strings.TrimPrefix(arg, "--to="))
		case arg == "--remote" || arg == "-remote":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--remote needs a URL")
			}
			i++
			opts.remote = args[i]
		case strings.HasPrefix(arg, "--remote="):
			opts.remote = strings.TrimPrefix(arg, "--remote=")
		case arg == "--help" || arg == "-h":
			return opts, flag.ErrHelp
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			if seenValue {
				return opts, fmt.Errorf("unexpected extra argument %q", arg)
			}
			opts.value = arg
			seenValue = true
		}
	}
	if !seenValue {
		return opts, fmt.Errorf("missing value to convert")
	}
	if opts.direction != "roman" && opts.direction != "int" {
		return opts, fmt.Errorf("unsupported direction %q", opts.direction)
	}
	return opts, nil
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageText)
			return 0
		}
		fmt.Fprintf(stderr, "roman: %v\n\n%s", err, usageText)
		return 2
	}

	var result string
	if opts.remote != "" {
		result, err = convertRemote(ctx, opts.remote, opts.value, opts.direction)
	} else {
		result, err = Convert(opts.value, opts.direction)
	}
	if err != nil {
		fmt.Fprintf(stderr, "roman: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, result)
	return 0
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
