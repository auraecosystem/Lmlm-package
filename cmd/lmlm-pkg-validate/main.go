package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/auraecosystem/Lmlm-package/internal/manifest"
)

func main() {
	schemaPath := flag.String("schema", "schema/lmlm.package.v1.schema.json", "path to the LPS v1 JSON Schema")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: lmlm-pkg-validate [options] <manifest.yaml>\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	manifestPath := flag.Arg(0)
	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read manifest: %v\n", err)
		os.Exit(1)
	}
	schemaData, err := os.ReadFile(*schemaPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read schema: %v\n", err)
		os.Exit(1)
	}
	if err := manifest.ValidateYAML(manifestData, schemaData); err != nil {
		fmt.Fprintf(os.Stderr, "invalid manifest: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("valid LMLM package manifest: %s\n", manifestPath)
}
