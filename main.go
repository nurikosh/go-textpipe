package main

import (
	"fmt"
	"os"
	"strings"

	helper "go-reloaded/funcs"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . sample.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]
	
	if !strings.HasSuffix(inputFile, ".txt"){
		fmt.Println("input file is not a .txt file")
		return
	}
	
	if !strings.HasSuffix(outputFile, ".txt"){
		fmt.Println("output file is not a .txt file")
		return
	}

	if inputFile == outputFile{
		fmt.Println("Files cannot be the same")
		return
	}
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(content)
	text = helper.RunPipeline(text)
	err = os.WriteFile(outputFile, []byte(text), 0o666)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
}
