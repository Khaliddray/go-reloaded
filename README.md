# Go Reloaded

A Go command-line text processor that applies formatting directives and
corrects selected punctuation and article usage in a text file.

## Overview

Go Reloaded reads an input file, processes its text, and writes the result to a
separate output file. It automates common text transformations; it is not a
general-purpose grammar checker.

## Problem addressed

The tool automates repetitive edits such as converting number-base markers,
changing the case of preceding words, and normalizing punctuation.

## Features

- Converts the word immediately before `(hex)` from hexadecimal and `(bin)`
  from binary to decimal.
- Supports `(up)`, `(low)`, and `(cap)` modifiers for the preceding word. A
  count can be supplied, for example `(up, 3)`, to modify several preceding
  words.
- Changes `a`/`an` based on the next word's initial ASCII letter; `h` is treated
  as a vowel by the current rule.
- Removes spaces inside paired single or double quotes.
- Removes spaces before common punctuation and inserts a space after
  punctuation when text follows it.
- Preserves line breaks while processing each line.

## Technology and architecture

- **Language:** Go (module language version 1.22.2)
- **Dependencies:** Go standard library only
- **Interface:** Local command-line application; no HTTP or network API.

The entry point in `go-reloaded/editor-tool/main.go` handles command-line
arguments and file I/O. It passes input to `internal.Processor`, which applies
base conversion, case modifiers, article correction, quote spacing, and
punctuation spacing in that order.

## Project structure

```text
.
├── README.md
└── go-reloaded/
    ├── README.md
    └── editor-tool/
        ├── go.mod
        ├── main.go
        ├── internal/
        │   ├── article.go
        │   ├── base.go
        │   ├── cases.go
        │   ├── processor.go
        │   ├── punctuation.go
        │   ├── processor_test.go
        │   └── quote.go
        ├── sample.txt
        └── result.txt
```

`sample.txt` and `result.txt` are example input and output files.

## Requirements and installation

Install Go 1.22.2 or newer. From the repository root, enter the module directory:

```sh
cd go-reloaded/editor-tool
```

There are no third-party dependencies to install.

## Configuration

The application has no environment-variable or configuration-file requirements.
Input and output paths are passed as command-line arguments.

## Run

From `go-reloaded/editor-tool`, run:

```sh
go run . sample.txt output.txt
```

The command syntax is:

```text
go run . <input-file> <output-file>
```

The output file is created or overwritten. Choose a separate output path if the
input should be retained.

## API

There is no network API. Text-processing functions in the `internal` package
are implementation details, not a separately versioned public library.

## Testing and static checks

Run the tests and vet checks from `go-reloaded/editor-tool`:

```sh
go test ./...
go vet ./...
```

## Build and deployment

Build a local executable from `go-reloaded/editor-tool`:

```sh
go build -o go-reloaded .
./go-reloaded sample.txt output.txt
```

This is a local CLI tool; no server or deployment service is required. Distribute
the executable for the target operating system and architecture with any input
files it must process.

## Security considerations

- The program processes local files and makes no network requests.
- The output path is written with `os.WriteFile`; an existing file at that path
  is truncated and replaced. Check the paths before running it.
- The complete input file is read into memory, so very large or untrusted files
  can consume significant memory.
- The tool applies simple text rules and should not be relied on for
  security-sensitive validation or comprehensive grammar correction.

## Potential future improvements

- Expand article handling for Unicode and pronunciation-based exceptions.
- Define and validate behavior for malformed transformation directives.
- Add streaming support for very large files and consider safer/atomic output
  writing.
- Expand automated coverage for edge cases and end-to-end file handling.

## Author and license

The repository does not identify an author or specify a license.
