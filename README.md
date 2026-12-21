# art-interface

A Go web interface for **art-decoder**. Paste compact text to expand it into ASCII art, or turn repeated patterns in existing artwork into shorthand. The input stays visible beside the latest result or error so you can edit it and try again.

## Setup and installation

Install Go 1.27.4 or later, as specified in [go.mod](go.mod). The project includes the codec and uses only the Go standard library. No separate decoder executable or JavaScript tooling is required.

From the project directory containing `go.mod`, start the server with

```sh
go run .
```

Open [http://localhost:8080](http://localhost:8080) in a browser. Keep the terminal open while using the app. Press **Ctrl+C** to stop the server.

Run the command from the project root so Go can find the HTML templates and stylesheet. If port 8080 is already in use, stop the other server before starting this one.

## Usage

### Decode a drawing

Paste these three lines into **Input** and select **DECODE**.

```text
[9 #]
#[7  ]#
[9 #]
```

The **Output** panel should show a hollow rectangle.

```text
#########
#       #
#########
```

Each group follows the format `[count pattern]`. The count is a non-negative integer. The first space separates the count from the pattern. In `[7  ]`, the second space is the character repeated seven times.

Patterns can contain several characters. For example, `[3 /\]` expands to `/\/\/\`. Text outside groups and line breaks are preserved. Square brackets are reserved for groups, which cannot be nested.

Try `[abc #]` to see an error. Correct the count in **Input** and submit again to replace the error with the latest result.

### Encode and clear

- **ENCODE** looks for repeated patterns on the server. Try `#########` to get `[9 #]`. Short runs may stay unchanged. The encoder rejects literal square brackets.
- **CLEAR** redirects to the empty home page.
- **About** explains the format.


## Project structure

| Path | Responsibility |
| --- | --- |
| [main.go](main.go) | HTTP routes, form handling and HTML rendering in package `main` |
| [codec/](codec/) | Parsing, validation, decoding, encoding and unit tests in a separate package |
| [html/](html/) | Home, result and About templates |
| [static/style.css](static/style.css) | Layout, typography and colours |
| [ascii/](ascii/) | Sample text artwork |

## Tests

Run all tests from the project root, then check statement coverage for the codec.

```sh
go test ./...
go test -cover ./codec
```

The unit tests exercise the parser, decoder and encoder independently of the web server.
