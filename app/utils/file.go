package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GetExecutablePath(command string) (string, error) {
	paths := strings.Split(os.Getenv("PATH"), ":")
	for _, path := range paths {
		filePath := filepath.Join(path, command)
		if info, err := os.Stat(filePath); err == nil && !os.IsNotExist(err) && !os.IsPermission(err) && (info.Mode()&0111) != 0 {
			return filePath, nil
		}
	}
	return "", fmt.Errorf("command not found")
}
