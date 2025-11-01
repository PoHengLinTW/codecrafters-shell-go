package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/builtin"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Fprint(os.Stdout, "$ ")
		// Read	
		scanner.Scan()
		if scanner.Err() != nil {
			fmt.Fprintf(os.Stdout, "error: %v\n", scanner.Err())
			continue
		}
		line := scanner.Text()

		// Eval
		raw := strings.Fields(line)
		command := raw[0]

		if cmd, ok := builtin.Commands[command]; ok {
			cmd(raw[1:])
		} else {
			fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
		}
	}
}
