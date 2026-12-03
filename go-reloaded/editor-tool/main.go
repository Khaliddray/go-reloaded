package main

import (
	"fmt"
	"os"

	"editor-tool/internal"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run . <input-file> <output-file>")
		os.Exit(2)
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading file:", err)
		os.Exit(1)
	}
	result := internal.Processor(string(content))

	if err := os.WriteFile(outputFile, []byte(result), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "Error writing file:", err)
		os.Exit(1)
	}
	fmt.Println("processing completed: file saved to", outputFile)
}
