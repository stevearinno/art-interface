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

<ol>
<li>

Start the server from the project root:

```bash
go run ./cmd/server
```

Or run a pre-built binary:

```bash
./server
```

</li>
<li>

Open your browser and go to:

```text
http://localhost:8080
```

</li>
<li>

Enter text in the input box, optionally check Optimize encoding, and click Encode or Decode.

</li>
<li>

Press `Ctrl` + `C` in the terminal to stop the server.

</li>
<li>

**[Optional]** For running the test files:

```bash
go test ./...
```

</li>
</ol>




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

<ol>
<li>

**Color and Formatting:** Includes various text color, background color, and text formatting.

</li>
<li>

**External CSS:** Utilizes an external CSS file to define the formatting of the HTML file.

</li>
<li>

**Art Encoder:** Facilitates the encoding of ASCII art, which is handled by the server.

</li>
<li>

**Optimized Encoder:** Provides options for whether the encoder optimizes the output.

</li>
</ol>


## Credits

Stefanus Wirdatmadja - ``k-swirdat``

Gitea: [stefanuswirdatmadja](https://gitea.kood.tech/stefanuswirdatmadja)

Github: [stevearinno](https://github.com/stevearinno)
