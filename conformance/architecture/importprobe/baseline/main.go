// Command baseline is architecture's import-probe baseline: byte-for-byte
// the same program as ./candidate except it imports nothing from evo. See
// candidate/main.go for the comparison this pair supports.
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	_, _ = os.Stdout.WriteString(fmt.Sprintln(runtime.NumGoroutine()))
}
