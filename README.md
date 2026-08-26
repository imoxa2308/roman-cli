# roman-cli

Convert between integers and Roman numerals from the command line, with strict
validation in both directions and an optional HTTP endpoint mode.

## Quick start

    go run . 1987 --to roman
    MCMLXXXVII

    go run . MCMLXXXVII --to int
    1987

Build a standalone binary and keep it on your path:

    go build -o roman .
    ./roman 2024 --to roman

## How it works

`ToRoman` walks a fixed table of value and symbol pairs from largest to
smallest, subtracting as it goes. `FromRoman` does the reverse pass and then
re-encodes the parsed value: if the round-trip does not reproduce the input
exactly, the input is rejected as non-canonical. That single check rejects
`IIII`, `IC`, `VX`, and every other near-miss without a hand-written grammar.

Accepted integers are limited to 1..3999, which is the range classical
subtractive notation can express cleanly.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--to` | `roman` | Direction of the conversion: `roman` or `int` |
| `--remote` | empty | POST the conversion to an HTTP endpoint instead of solving locally |
| `-h`, `--help` | | Print usage |

Exit codes: `0` success, `1` conversion or network failure, `2` bad arguments.

## Remote endpoint mode

With `--remote` the CLI sends a JSON body and expects a JSON reply, which is
handy when the same conversion table is shared by several services.

    ./roman 1987 --to roman --remote http://127.0.0.1:8080/convert

Request body:

    {"value": "1987", "direction": "roman"}

Response body:

    {"result": "MCMLXXXVII", "error": ""}

A non-empty `error` field, a transport failure, or a non-200 status is
reported on stderr and exits with code 1.

## Project layout

    main.go        argument parsing, exit codes, stdout and stderr wiring
    roman.go       conversion core and validation errors
    remote.go      HTTP client used by --remote
    roman_test.go  unit tests for both modes

## Development and tests

The module has no third-party dependencies. Clone it and run the suite:

    git clone https://github.com/imoxa2308/roman-cli
    cd roman-cli
    go test ./...
    go vet ./...

Tests use `net/http/httptest` for the remote path, so nothing external is
contacted during `go test`.

## Limitations

- Values outside 1..3999 are rejected; there is no overline support.
- Lowercase input is accepted, but output is always uppercase.
- The remote endpoint must speak the small JSON contract shown above.
- Licensed under MIT; see LICENSE.
