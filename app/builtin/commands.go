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
	if len(args) < 2 {
		fmt.Println("exit: invalid argument")
		return
	}
	exitCode, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Println("exit: invalid argument")
		return
	}
	os.Exit(exitCode)
}

func Type(args []string) {
	if len(args) < 2 {
		fmt.Println("type: invalid argument")
		return
	}
	if _, ok := Commands[args[1]]; ok {
		fmt.Printf("%s is a shell builtin\n", args[1])
	} else {
		fmt.Printf("%s: not found\n", args[1])
	}
}
