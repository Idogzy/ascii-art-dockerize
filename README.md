# ASCII Art Web - Dockerized

## Description

A Go web application that converts user-supplied text into ASCII art using one of three banner styles (standard, shadow, thinkertoy). The result is displayed on the page with a choice of color themes. The application is containerized with Docker.

## Authors

- Kamolideen Gbenle (https://acad.learn2earn.ng/git/kgbenle)
- John Idoghor (https://acad.learn2earn.ng/git/jidoghor)
- Success Onyeike (https://acad.learn2earn.ng/git/sonyeike)

## Usage: How to Run

### Without Docker
```bash
go run .
```
The server starts on `:8087`.

### With Docker
```bash
docker build -t ascii-art-web .
docker run -p 8087:8087 ascii-art-web
```

Then visit `http://localhost:8087`.

## Implementation Details: Algorithm

1. The user submits text and a banner style via an HTML form (POST `/ascii-art`).
2. The handler calls `processor(text, style)`.
3. `GetBanner(style)` fetches the corresponding banner file from a remote URL. The file contains 95 printable ASCII characters (code points 32–126), each represented by 8 rows of text (9 lines per character including a blank separator).
4. `buildBanner(input, banner)` splits the input by newlines. For each line, it iterates over every character. For each character, it computes the index into the banner slice as `(codePoint-32)*9 + 1 + row` and writes that row's art to the result. Characters outside the printable ASCII range (32–126) are skipped. Newline characters in the input produce blank-line separators in the output.
5. The resulting string is rendered back to the user in the HTML template.
