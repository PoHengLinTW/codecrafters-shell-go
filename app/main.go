package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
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

		switch command {
			case "exit":
				if len(raw) < 2 {
					fmt.Fprintf(os.Stdout, "exit: invalid argument\n")
					continue
				}
				exitCode, err := strconv.Atoi(raw[1])
				if err != nil {
					fmt.Fprintf(os.Stdout, "exit: invalid argument\n")
					continue
				}
				os.Exit(exitCode)
			case "echo":
				fmt.Fprintf(os.Stdout, "%s\n", strings.Join(raw[1:], " "))
			default:
				fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
		}
	}
}
