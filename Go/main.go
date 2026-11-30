// Command hello reads a dial-rotation puzzle input file, applies each
// line's L/R rotation to a 0-99 dial starting from a given position, and
// reports how many times the dial lands on or sweeps across 0.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: %s <start-position> <input-file>\n", os.Args[0])
		os.Exit(1)
	}

	start, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid start position %q: %v\n", os.Args[1], err)
		os.Exit(1)
	}

	inputPath := filepath.Join(projectRoot(), os.Args[2])

	var zeroCount int
	err = processLines(inputPath, trackRotations(start, &zeroCount))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error processing %s: %v\n", inputPath, err)
		os.Exit(1)
	}
	fmt.Printf("landed on or passed through 0: %d\n", zeroCount)
}

// projectRoot returns the repository root, one directory above the Go module,
// so that input paths can be given relative to it regardless of the caller's
// working directory.
func projectRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(file))
}

// processLines reads path one line at a time and calls fn with each line's
// 1-based number and contents. The line slice is reused across calls to
// avoid per-line allocation, so fn must copy it if it needs to retain the
// data beyond the call.
func processLines(path string, fn func(lineNumber int, line []byte) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNumber := 1
	for scanner.Scan() {
		if err := fn(lineNumber, scanner.Bytes()); err != nil {
			return err
		}
		lineNumber++
	}
	return scanner.Err()
}

// dialSize is the number of positions on the dial. It wraps like a clock
// face: rotating left past 0 lands on dialSize-1, and rotating right past
// dialSize-1 lands on 0.
const dialSize = 100

// trackRotations returns a processLines callback that starts a dial at
// start and applies each line's rotation (e.g. "R8" or "L19") to it in
// turn, printing the resulting position after every line. Each time a
// rotation's sweep lands on or passes through 0, *zeroCount is incremented;
// read it only after processLines has returned.
func trackRotations(start int, zeroCount *int) func(lineNumber int, line []byte) error {
	position := start
	return func(lineNumber int, line []byte) error {
		direction, distance, err := parseRotation(line)
		if err != nil {
			return fmt.Errorf("line %d: %w", lineNumber, err)
		}
		var zeroCrossings int
		position, zeroCrossings = rotate(position, direction, distance)
		*zeroCount += zeroCrossings
		
		return nil
	}
}

// rotate applies a single rotation to position, returning the result
// wrapped to [0, dialSize) and the number of times the sweep from position
// landed on or passed through 0 (a rotation of dialSize or more can do so
// more than once).
func rotate(position int, direction byte, distance int) (newPosition, zeroCrossings int) {
	// zeroCrossings counts the multiples of dialSize strictly between the
	// unwrapped start and end of the sweep (exclusive of the start, since
	// that position was already counted by whichever rotation landed on
	// it; inclusive of the end, since landing on 0 counts too).
	//
	// Going right (increasing), that range is (position, newPosition], and
	// since 0 <= position < dialSize, floorDiv(position, dialSize) is
	// always 0, so the count collapses to floorDiv(newPosition, dialSize).
	//
	// Going left (decreasing), the same range runs the other way,
	// [newPosition, position), so the side that's exclusive/inclusive
	// flips: it's floorDiv(position-1, dialSize) - floorDiv(newPosition-1,
	// dialSize), with the -1 shift moving each endpoint onto the correct
	// side of its boundary for a decreasing sweep.
	if direction == 'L' {
		newPosition = position - distance
		zeroCrossings = floorDiv(position-1, dialSize) - floorDiv(newPosition-1, dialSize)
	} else {
		newPosition = position + distance
		zeroCrossings = floorDiv(newPosition, dialSize)
	}

	newPosition %= dialSize
	if newPosition < 0 {
		newPosition += dialSize
	}
	return newPosition, zeroCrossings
}

// floorDiv returns the floor of a/b (rounding toward negative infinity),
// unlike Go's built-in / which truncates toward zero.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// parseRotation parses a line such as "R8" or "L19" into its direction and
// distance by reading the bytes directly, without allocating.
func parseRotation(line []byte) (direction byte, distance int, err error) {
	if len(line) < 2 {
		return 0, 0, fmt.Errorf("rotation %q is too short", line)
	}

	direction = line[0]
	if direction != 'L' && direction != 'R' {
		return 0, 0, fmt.Errorf("rotation %q has an unknown direction", line)
	}

	for _, c := range line[1:] {
		if c < '0' || c > '9' {
			return 0, 0, fmt.Errorf("rotation %q has a non-digit distance", line)
		}
		distance = distance*10 + int(c-'0')
	}

	return direction, distance, nil
}
