# temptable-cli

Prints a Celsius to Fahrenheit conversion table. Ranges come from flags or a single line on standard input, so the same binary works for quick lookups and for scripted batches.

## Quick start

```console
$ git clone https://github.com/pelageyxtsiol1983r/temptable-cli
$ cd temptable-cli
$ go run . --from 0 --to 100 --step 20
```

```text
 Celsius Fahrenheit
    0.0       32.0
   20.0       68.0
   40.0      104.0
   60.0      140.0
   80.0      176.0
  100.0      212.0
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--from` | `0` | first Celsius value |
| `--to` | `100` | last Celsius value, inclusive |
| `--step` | `10` | increment in Celsius, must be positive |
| `--decimals` | `1` | digits after the decimal point, 0 through 6 |
| `--stdin` | `false` | read `from to step` from standard input |

## Reading a range from stdin

```console
$ echo "-40 40 20" | go run . --stdin --decimals 0
 Celsius Fahrenheit
   -40.0      -40.0
   -20.0       -4.0
     0.0       32.0
    20.0       68.0
    40.0      104.0
```

Blank input, wrong field counts, and non-numeric tokens all fail before any row is printed.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | table printed |
| `1` | invalid range, step, or input |

## Tests

```console
$ go test ./...
```

The table math is checked at both endpoints, and the flag and stdin paths are exercised through `run`.
