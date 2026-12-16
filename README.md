# Art interface

A user-friendly web interface for art codec. Users can convert encoded strings into text-based art and vice versa.  This tool supports for repeating 1 and 2 characters only.

## Table of contents
- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [Project structure](#project-structure)
- [Bonus features](#bonus-features)

## Features

- **Art Decoder:** Converts a run length encoded plain text into a text-based art.

- **Error Handling:** Validates the input if the count number is valid, the string is not empty, or the square brackets are balanced.


## Installation

Through Gitea:
```bash
git clone https://gitea.kood.tech/stefanuswirdatmadja/interface.git
cd interface
go build -o server ./cmd/server
```

Through Github:
```bash
git clone https://github.com/stevearinno/art-interface.git
cd interface
go build -o server ./cmd/server
```

## Usage

Ensure you have Go installed (version 1.25 or higher is recommended).

```bash
go run ./cmd/server
```
or

```bash
./server
```


## Project structure

```
.
├── go.mod
├── cmd
│   └── server
│       └── main.go           # Starts HTTP server, serves assets/templates, handles form requests
├── internal                 
│   └── rle
│       ├── decode.go         # Validates the input and decodes RLE into a full plain art text
│       ├── encode.go         # Encodes plain text using RLE
│       ├── decode_test.go    # Unit tests for decoding
│       └── encode_test.go    # Unit tests for encoding
└── web
    ├── static
    │   └── style.css         # Page layout and styling
    └── templates
        └── index.html        # Main entry point for the website

```

## Bonus features

1. **Color and Formatting:** Includes various text color, background color, and text formatting.

2. **External CSS:** Utilizes an external CSS file to define the formatting of the HTML file.

3. **Art Encoder:** Fascilitates the encoding of the ASCII art which is done by the server.

4. **Optimized Encoder:** Provides options whether the encoder optimizes the output.


## Credits

Stefanus Wirdatmadja - ``k-swirdat``

Gitea: [stefanuswirdatmadja](https://gitea.kood.tech/stefanuswirdatmadja)

Github: [stevearinno](https://github.com/stevearinno)
