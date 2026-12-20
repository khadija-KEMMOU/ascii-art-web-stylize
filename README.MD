# ascii-art-web

## Description

ascii-art-web is a small web server written in Go. It is the web version of the
earlier ascii-art project: you type some text in a web page, choose a banner
(`standard`, `shadow` or `thinkertoy`), and the server answers with the text
drawn as ASCII art.

## Authors

- (names to be added)

## Usage

Requirements: Go. Only the standard library is used.

From the project root, run:

```
go run .
```

Then open http://localhost:8080 in a browser. Type your text (press Enter for a
new line), pick a banner and click **Generate**. Stop the server with Ctrl+C.

To run the tests:

```
go test ./...
```

The server reads files by relative path, so run it from the project root and keep
these folders together with it: `banner/`, `templates/` and `static/`.

### Endpoints

| Method | Path | What it does |
|---|---|---|
| GET | `/` | Sends the main page |
| POST | `/ascii-art` | Receives `text` and `banner`, sends the page with the art |
| GET | `/static/style.css` | Sends the stylesheet |

### Status codes

| Code | When |
|---|---|
| 200 | The page or the art was sent correctly |
| 400 | Empty text, unknown banner, or a character that has no art (the form is shown again with a message) |
| 404 | Unknown path, or a missing template or banner file |
| 405 | Wrong HTTP method for the path |
| 500 | Unexpected error, for example a banner file that was modified |

## Implementation details

### Project layout

```
main.go            starts the server and connects each path to its handler
handlers/          HTTP handlers and the page rendering
helpers/           the ASCII art logic
banner/            the three banner files
templates/         index.html, filled in by Go's html/template
static/            style.css
```

### Algorithm

1. **Loading a banner.** The banner file is read, `\r\n` is replaced by `\n`, and
   it is split into lines. Its SHA-256 checksum is compared with the expected
   one, so a modified or incomplete file is refused instead of crashing the
   server.
2. **Finding a character.** Every banner holds the printable ASCII characters
   (32 to 126). Each character takes 8 lines, followed by a separator line, so
   the art of a character starts at line `(char - 32) * 9 + 1`.
3. **Drawing a line of text.** The terminal and the browser print top to bottom,
   so the art is built row by row: for each of the 8 rows, the matching row of
   every character is joined, and then the next row starts.
4. **Several lines.** The text is split on line breaks. A form sends them as
   `\r\n`, which is normalized first. Each non-empty line is drawn with step 3,
   and an empty line gives one blank line.
5. **Validation.** Every line is checked before drawing. Characters outside
   32 to 126 are refused, because they have no art.

### Server

- `GET /` and `POST /ascii-art` are handled by `Home` and `Art` in `handlers/`.
- The page is built in memory first and sent only when it is complete, so an
  error while filling the template can still answer with a proper 500.
- `html/template` escapes the user's text, so characters like `<` and `>` are
  shown as text and cannot break the page.
- The art is shown inside a `<pre>` element, which keeps every space and line
  break.
- The text and the banner chosen by the user are sent back to the form, so they
  stay after clicking Generate.
- The kind of error decides the status code: the user's mistakes (`ErrBadInput`)
  give 400, a missing file gives 404, and anything else gives 500.