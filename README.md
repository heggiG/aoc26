# Advent of Code 2026

Again trying to improve my understanding of the go programming language

## Structure

```
go.work          # Go workspace: verbindet alle Module unten
shared/          # module aoc26/shared  – gemeinsame Helfer (Reader, Vec2i, ...)
day1/            # module aoc26/day1    – package main
  day1.go
  day1.txt       # Input (nicht eingecheckt)
day2/ ...
inputs/          # optional: test<n>.txt
```

Jeder Tag ist ein eigenes Modul mit `package main`. Shared-Code wird mit
`import "aoc26/shared"` eingebunden und als `shared.Reader(...)`,
`shared.Vec2i{...}` usw. verwendet. Nur großgeschriebene Bezeichner aus
`shared` sind in den Tagen sichtbar.

### Neuen Tag anlegen

```sh
mkdir day11 && cd day11
go mod init aoc26/day11
cd .. && go work use ./day11
```

## Usage

You can use `run.sh <n>` to run any given day with the input `day<n>/day<n>.txt`
(or `inputs/day<n>.txt`). When using the `-t` option, it will use `test<n>.txt`
instead. The program runs inside its day folder.

The `-b` flag can be used to build a binary of the given day (to `linux/amd64`),
written to `day<n>/day<n>`.

On Windows, use `.\run.ps1 <n>` with the same options (`-t`, `-b`). If script
execution is blocked, run it once via
`powershell -ExecutionPolicy Bypass -File .\run.ps1 <n>` or allow local scripts
with `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`.

Without the script: `go run ./day7 < day7/day7.txt`, `go build ./...` does not
work across modules – use `go build ./day7` per module or `go vet ./day7/...`.
