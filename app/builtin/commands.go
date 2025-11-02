package builtin

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

var Commands map[string]func([]string)

func init() {
	Commands = map[string]func([]string){
		"echo": Echo,
		"exit": Exit,
		"type": Type,
		"pwd":  Pwd,
		"cd":   Cd,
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
	filePath, err := utils.GetExecutablePath(command)
	if err != nil {
		fmt.Printf("%s: not found\n", command)
		return
	}

	fmt.Printf("%s is %s\n", command, filePath)
}

func Pwd(args []string) {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("pwd: error getting current directory")
		return
	}
	fmt.Println(dir)
}

func Cd(args []string) {
	if len(args) < 1 {
		fmt.Println("cd: invalid argument")
		return
	}
	dir := args[0]

	if dir == "~" {
		dir = os.Getenv("HOME")
	} else if dir == "-" {
		dir = os.Getenv("OLDPWD")
	}

	// Check if directory exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		fmt.Printf("cd: %s: No such file or directory\n", dir)
		return
	}

	err := os.Chdir(dir)
	if err != nil {
		fmt.Println("cd: error changing directory")
		return
	}

	oldPwd, _ := os.Getwd()
	if oldPwd != dir {
		os.Setenv("OLDPWD", oldPwd)
	}

	os.Setenv("PWD", dir)
}
