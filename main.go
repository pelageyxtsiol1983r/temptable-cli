package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `temptable prints a Celsius to Fahrenheit table.

Usage:
  temptable [--from 0] [--to 100] [--step 10] [--decimals 1] [--stdin]
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "temptable:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	from := fs.Float64("from", 0, "first Celsius value")
	to := fs.Float64("to", 100, "last Celsius value")
	step := fs.Float64("step", 10, "increment in Celsius")
	decimals := fs.Int("decimals", 1, "digits after the decimal point")
	useStdin := fs.Bool("stdin", false, "read \"from to step\" from standard input")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\n%s", err, usage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q\n%s", fs.Arg(0), usage)
	}
	if *decimals < 0 || *decimals > 6 {
		return fmt.Errorf("decimals must be between 0 and 6, got %d", *decimals)
	}

	start, end, inc := *from, *to, *step
	if *useStdin {
		spec, err := ParseSpec(stdin)
		if err != nil {
			return err
		}
		start, end, inc = spec.From, spec.To, spec.Step
	}

	rows, err := Generate(start, end, inc)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(stdout, Format(rows, *decimals))
	return err
}
