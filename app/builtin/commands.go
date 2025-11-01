package builtin

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var Commands map[string]func([]string)

func init() {
	Commands = map[string]func([]string){
		"echo": Echo,
		"exit": Exit,
		"type": Type,
	}
}

func Echo(args []string) {
	fmt.Println(strings.Join(args, " "))
}

func Exit(args []string) {
	if len(args) < 1 {
		fmt.Println("exit: invalid argument")
		return
	}
	exitCode, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("exit: invalid argument")
		return
	}
	os.Exit(exitCode)
}

func Type(args []string) {
	if len(args) < 1 {
		fmt.Println("type: invalid argument")
		return
	}
	if _, ok := Commands[args[0]]; ok {
		fmt.Printf("%s is a shell builtin\n", args[0])
	} else {
		fmt.Printf("%s: not found\n", args[0])
	}
}
