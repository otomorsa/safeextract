// Command safeextract unpacks tar archives into a destination directory
// while refusing entries that would escape it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/otomorsa/safeextract/extract"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "safeextract: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: safeextract bundle.tar --dir out/")
	}
	archive := args[0]

	fs := flag.NewFlagSet("safeextract", flag.ContinueOnError)
	fs.SetOutput(out)
	dir := fs.String("dir", ".", "destination directory")
	dryRun := fs.Bool("dry-run", false, "report planned writes without touching disk")
	maxMiB := fs.Int64("max-mib", 64, "largest single entry accepted, in MiB")
	maxEntries := fs.Int("max-entries", 4096, "largest number of archive members accepted")
	fs.Usage = func() {
		fmt.Fprintf(out, "usage: safeextract bundle.tar --dir out/\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if *maxMiB <= 0 || *maxEntries <= 0 {
		return errors.New("limits must be positive")
	}

	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()

	res, err := extract.Extract(file, extract.Options{
		Dir:        *dir,
		DryRun:     *dryRun,
		MaxBytes:   *maxMiB << 20,
		MaxEntries: *maxEntries,
	})
	if err != nil {
		return err
	}
	verb := "wrote"
	if *dryRun {
		verb = "would write"
	}
	fmt.Fprintf(out, "%s %d files and %d directories (%d bytes)\n", verb, res.Files, res.Directories, res.Bytes)
	for _, name := range res.Skipped {
		fmt.Fprintf(out, "skipped %s\n", name)
	}
	return nil
}
