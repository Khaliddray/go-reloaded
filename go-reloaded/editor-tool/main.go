package main

import (
	"fmt"
	"os"
	"editor-tool/internal"
)
func main(){
	if len(os.Args) < 3{
		fmt.Println("usage: go run . sample.txt result.txt")
		return
	}
	InputFile := os.Args[1]
	OutputFile := os.Args[2]

	content, err := os.ReadFile(InputFile)
	if err != nil{
		fmt.Println("Error reading file", err)
		return
	}
	result := internal.Processor(string(content))

	err = os.WriteFile(OutputFile, []byte(result), 0644)
	if err != nil{
		fmt.Println("Error writing file", err)
	}
	fmt.Println("processing completed: file saved to", OutputFile)
}