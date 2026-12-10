#!/bin/sh
# Runs or builds an AoC day. Each day is its own Go module in day<n>/,
# all modules (incl. shared/) are tied together by go.work.
#
#   ./run.sh 7       -> go run ./day7 < day7/day7.txt
#   ./run.sh 7 -t    -> go run ./day7 < day7/test7.txt (or inputs/test7.txt)
#   ./run.sh 7 -b    -> GOOS=linux GOARCH=amd64 go build -o day7/day7 ./day7
set -eu
cd "$(dirname "$0")"

usage() {
	echo "Usage: $0 <day> [-bt]" >&2
	exit 1
}

BUILD=0
TEST=0
DAY=""
for arg in "$@"; do
	case "$arg" in
		-b) BUILD=1 ;;
		-t) TEST=1 ;;
		-bt|-tb) BUILD=1; TEST=1 ;;
		-*) usage ;;
		*)  DAY=$arg ;;
	esac
done

case "$DAY" in
	''|*[!0-9]*) usage ;;
esac

DIR="day$DAY"
[ -d "$DIR" ] || { echo "No directory $DIR" >&2; exit 1; }

if [ "$BUILD" -eq 1 ]; then
	GOOS=linux GOARCH=amd64 go build -o "$DIR/day$DAY" "./$DIR"
	echo "built $DIR/day$DAY"
	exit 0
fi

NAME="day$DAY.txt"
[ "$TEST" -eq 1 ] && NAME="test$DAY.txt"

# Input liegt im Tagesordner, alternativ in inputs/
INPUT=""
for f in "$DIR/$NAME" "inputs/$NAME"; do
	[ -f "$f" ] && { INPUT="$f"; break; }
done
[ -n "$INPUT" ] || { echo "No input $DIR/$NAME or inputs/$NAME" >&2; exit 1; }

# Programm im Tagesordner ausführen, damit relative Pfade (z.B. Output-Dateien) dort landen
INPUT_ABS="$(pwd)/$INPUT"
cd "$DIR"
go run . < "$INPUT_ABS"
