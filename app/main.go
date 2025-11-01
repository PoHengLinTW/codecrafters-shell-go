package main

import (
	"fmt"
	"os"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

func main() {
	fmt.Fprint(os.Stdout, "$ ")
	var input string
	fmt.Fscanln(os.Stdin, &input)
	fmt.Fprintf(os.Stdout, "%s: command not found\n", input)
}
