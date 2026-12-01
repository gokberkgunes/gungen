package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"gungen/internal/ui"
)

func run(args []string) error {
	flags := flag.NewFlagSet("gungen", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	data := flags.String("data", "", "use a custom data file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(os.Stderr)
			fmt.Fprintln(flags.Output(), "Usage: gungen [--data file]")
			flags.PrintDefaults()
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return ui.Run(*data)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gungen:", err)
		os.Exit(1)
	}
}
