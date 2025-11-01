package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/builtin"
	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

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
		args := raw[1:]

		if cmd, ok := builtin.Commands[command]; ok {
			cmd(args)
		} else if filePath, err := utils.GetExecutablePath(command); err == nil {
			cmd := exec.Command(filePath, args...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		} else {
			fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
		}
	}
}
