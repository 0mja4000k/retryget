# retryget

`retryget` reads newline-delimited URLs and retries failed GETs with capped exponential backoff. It is built for post-backup checks against sqlite archive mirrors and other small HTTP endpoints.

## quick start

```sh
git clone https://github.com/0mja4000k/retryget
cd retryget
go build -o retryget .
./retryget urls.txt --attempts 4
```

## flags

| flag | default | notes |
| --- | --- | --- |
| `--attempts` | `3` | total tries per URL, including the first |
| `--timeout` | `10s` | per-request client timeout |
| `--base-delay` | `250ms` | first backoff sleep |
| `--max-delay` | `5s` | backoff cap |

`--attempts` also works after the file path.

## input

`urls.txt` is scanned line by line with `bufio.Scanner`. Blank lines and lines starting with `#` are skipped.

```text
# sqlite backup mirrors
https://sqlite.org/backup.html
https://sqlite.org/howtocorrupt.html
```

## output

Successful URLs print one `ok` line on stdout. Retries and failures go to stderr.

```text
ok https://sqlite.org/backup.html
retry 1/4 in 250ms: status 503 Service Unavailable
ok https://sqlite.org/howtocorrupt.html
fail https://sqlite.org/backup.html: after 4 attempts: status 503 Service Unavailable
```

## exit codes

| code | meaning |
| --- | --- |
| `0` | every URL returned a 2xx response |
| `1` | at least one URL failed or the input file could not be read |
| `2` | bad flags or missing input path |

## retry policy

2xx responses are drained and treated as success. 5xx and 429 responses are retried. Other 4xx responses stop immediately. The delay doubles from `--base-delay` and is capped at `--max-delay`.

## tests

```sh
go test ./...
```
