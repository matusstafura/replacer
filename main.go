package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

type pair struct {
	src string
	tgt string
}

func loadTranslations(csvFile string) ([]pair, error) {
	f, err := os.Open(csvFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	var pairs []pair
	for _, row := range rows[1:] {
		if len(row) < 2 {
			continue
		}
		pairs = append(pairs, pair{src: row[0], tgt: row[1]})
	}

	// longest first
	sort.Slice(pairs, func(i, j int) bool {
		return len(pairs[i].src) > len(pairs[j].src)
	})

	return pairs, nil
}

func applyTranslations(text string, pairs []pair) string {
	for _, p := range pairs {
		text = strings.ReplaceAll(text, p.src, p.tgt)
	}
	return text
}

func main() {
	var srcFile, trFile, outFile string

	// define flags
	flag.StringVar(&srcFile, "source", "", "Source file to read from")
	flag.StringVar(&srcFile, "s", "", "Source file (short)")

	flag.StringVar(&trFile, "translation", "", "CSV translation file")
	flag.StringVar(&trFile, "t", "", "CSV translation file (short)")

	flag.StringVar(&outFile, "output", "", "Output file to write to")
	flag.StringVar(&outFile, "o", "", "Output file (short)")

	// custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `Usage: %s [OPTIONS]

Replace text in a source file according to a CSV translation table.

Options:
  -s, --source        [Required] Path to the source file 
  -t, --translation   [Required] Path to the CSV file with translations
  -o, --output        [Optional] Path to the output file (default: output.txt)
  -h, --help          Show this help message

Translation CSV format should have two columns: source text, translated text.

Example:
  go run main.go -s source.txt -t translations.csv -o output.txt

Build source:
  go build -o text-replacer main.go

then run:
  ./text-replacer -s source.txt -t translations.csv -o output.txt
`, os.Args[0])
	}

	flag.Parse()

	if srcFile == "" || trFile == "" {
		fmt.Fprintln(os.Stderr, "Flags source and translation are required.")
		flag.Usage()
		os.Exit(1)
	}

	// Load source
	data, err := os.ReadFile(srcFile)
	if err != nil {
		log.Fatal(err)
	}

	// Load translations
	pairs, err := loadTranslations(trFile)
	if err != nil {
		log.Fatal(err)
	}

	// Apply
	result := applyTranslations(string(data), pairs)

	// Save output
	if outFile == "" {
		outFile = "output.txt"
	}

	if err := os.WriteFile(outFile, []byte(result), 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Saved translated file to", outFile)
}
