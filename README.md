# go-textpipe

A command-line tool for processing and transforming text files using a customizable pipeline of text operations, written in Go.

---

## Features

- **Text Transformation Pipeline:**  
  Processes text through a series of modular transformations (grammar, articles, case, commands).

- **Grammar & Punctuation Correction:**  
  Automatically fixes spaces, punctuation, and quote formatting.

- **Article Correction:**  
  Adjusts "a" vs. "an" usage based on following word.

- **Case Manipulation:**  
  Supports inline commands to convert words or groups of words to uppercase, lowercase, or capitalized form (e.g., `word (up)`, `phrase (cap, 2)`).

- **Hexadecimal & Binary Conversion:**  
  Inline commands convert numbers from hex or binary to decimal (e.g., `1a (hex)`, `1010 (bin)`).

- **Chained & Nested Commands:**  
  Supports chaining multiple commands on a word (e.g., `value (hex) (bin)`).

- **Quote Handling:**  
  Preserves and formats single and double quotes around words.

- **Safe File Handling:**  
  Prevents overwriting the input file and ensures only `.txt` files are processed.

- **Extensible Design:**  
  Easy to add new text processing modules via the `funcs/` package.

- **Simple CLI Usage:**  
  Run with `go run . input.txt output.txt`.

---

## Usage

```sh
go run . input.txt output.txt
```

- `input.txt`: Path to the input text file.
- `output.txt`: Path to the output text file (must be different from input).

---

## Example

```sh
go run . sample.txt result.txt
```

## Project Structure

```
main.go           # CLI entry point
funcs/            # Text transformation modules
  article.go
  case.go
  commands.go
  hexandbin.go
  pipeline.go
  punctuation.go
sample.txt        # Example input
result.txt        # Example output
to.txt            # (another sample file)
go.mod            # Go module file
```

---

## Extending

Add new transformations by creating a new `.go` file in `funcs/` and registering it in the pipeline.

---
