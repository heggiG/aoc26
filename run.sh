#!/bin/sh
# Runs or builds an AoC day.
#
#   ./run.sh 7       -> cat inputs/day7.txt | go run day7.go shared.go
#   ./run.sh 7 -b    -> GOOS=linux GOARCH=amd64 go build -o day7 day7.go shared.go
#   ./run.sh -b 7    -> same as above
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
		-*) usage ;;
		*)  DAY=$arg ;;
	esac
done

case "$DAY" in
	''|*[!0-9]*) usage ;;
esac

FILE="day$DAY.txt"
if [ "$TEST" -eq 1 ]; then
    FILE="test$DAY.txt"
fi

if [ "$BUILD" -eq 1 ]; then
	GOOS=linux GOARCH=amd64 go build -o "day$DAY" "day$DAY.go" shared.go
else
	cat "inputs/$FILE" | go run "day$DAY.go" shared.go
fi
