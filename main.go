package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . sample.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(content)
	text = FixPunctuation(text)
	text = ProcessCommands(text)

	err = os.WriteFile(outputFile, []byte(text), 0o666)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
}
