package builtin

import (
	"fmt"
	"os"
	"path/filepath"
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

	command := args[0]

	if _, ok := Commands[command]; ok {
		fmt.Printf("%s is a shell builtin\n", command)
		return
	}

	// Check from PATH
	paths := strings.Split(os.Getenv("PATH"), ":")
	for _, path := range paths {
		filePath := filepath.Join(path, command)
		// Check if file exists and executable
		if info, err := os.Stat(filePath); err == nil && !os.IsNotExist(err) && !os.IsPermission(err) && (info.Mode()&0111) != 0 {
			fmt.Printf("%s is %s\n", command, filePath)
			return
		}
	}

	fmt.Printf("%s: not found\n", command)
}
