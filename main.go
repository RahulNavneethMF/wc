package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	linesFlag := flag.Bool("l", false, "Print only line count")
	flag.Parse()

	var input string

	if flag.NArg() > 0 {
		filename := flag.Arg(0)
		data, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", filename, err)
			os.Exit(1)
		}
		input = string(data)
	} else {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
		input = string(data)
	}

	if *linesFlag {
		fmt.Printf("Line count: %d\n", CountLines(input))
	} else {
		words, lines, chars := CountAll(input)
		fmt.Printf("Word count: %d\n", words)
		fmt.Printf("Line count: %d\n", lines-1)
		fmt.Printf("Character count: %d\n", chars)
	}
}
