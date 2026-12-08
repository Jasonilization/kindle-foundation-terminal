package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"foundation-terminal/internal/epub"
	"foundation-terminal/internal/memlimit"
)

const legacyOutput = "state/epub-index.json"

func main() {
	memlimit.Apply()
	out := flag.String("out", "", "sidecar file for one EPUB, or output directory for multiple EPUBs")
	flag.Parse()
	if flag.NArg() < 1 {
		log.Fatal("usage: index-epub [-out sidecar.json|directory] file.epub [file.epub ...]")
	}
	multiple := flag.NArg() > 1
	directoryOut := multiple || (*out != "" && (strings.HasSuffix(*out, string(filepath.Separator)) || filepath.Ext(*out) == ""))
	if directoryOut && *out != "" {
		info, err := os.Stat(*out)
		if err == nil && !info.IsDir() {
			log.Fatalf("-out must be a directory when indexing multiple EPUBs: %s", *out)
		}
		if err != nil && !os.IsNotExist(err) {
			log.Fatal(err)
		}
	}

	failed := 0
	for _, path := range flag.Args() {
		idx, err := epub.Build(path)
		if err != nil {
			log.Printf("%s: %v", path, err)
			failed++
			continue
		}
		dest := *out
		if directoryOut {
			dir := dest
			if dir == "" {
				dir = filepath.Join("state", "epub-index")
			}
			dest = filepath.Join(dir, filepath.Base(epub.IndexPath("", path)))
		} else if dest == "" {
			dest = legacyOutput
		}
		if !filepath.IsAbs(dest) {
			dest = filepath.Clean(dest)
		}
		if err := epub.Write(idx, dest); err != nil {
			log.Printf("%s: %v", path, err)
			failed++
			continue
		}
		fmt.Printf("indexed %d designations from %s\ninto %s\nThe EPUB was not modified.\n", len(idx.Entries), path, dest)
	}
	if failed > 0 {
		log.Fatalf("failed to index %d EPUB(s)", failed)
	}
}
