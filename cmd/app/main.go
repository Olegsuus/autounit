package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Olegsuus/autounit/internal/gen"
	"github.com/Olegsuus/autounit/internal/scan"
)

func main() {
	pattern := flag.String("pattern", "./...", "import pattern to scan")
	out := flag.String("out", "", "optional output dir (defaults to each package dir)")
	fuzz := flag.Bool("fuzz", true, "emit fuzz harness where possible")
	maxComb := flag.Int("max-comb", 12, "max input combinations per function")
	flag.Parse()

	proj, err := scan.Scan(*pattern)
	if err != nil {
		log.Fatalf("scan: %v", err)
	}

	n, err := gen.Generate(proj, gen.Options{
		OutDir:          *out,
		EmitFuzz:        *fuzz,
		MaxCombinations: *maxComb,
	})
	if err != nil {
		log.Fatalf("generate: %v", err)
	}
	fmt.Fprintf(os.Stdout, "autounit: wrote %d test files\n", n)
}
