package config

import (
	"errors"
	"io/fs"
	"os"
	"strings"
)

const configFileName = ".aoc-tool.env"
const configDefaultContent = "AOC_SESSION=\nAOC_RUN="
const gitignoreContent = "\n\n.aoctool.env"

var loaded bool = false
var data map[string]string = map[string]string{}

func IsCreated() bool {
	exists, err := pathExists(configFileName)
	if err != nil {
		return true // fallback safeguard
	}
	return exists
}

func Setup() {
	os.WriteFile(configFileName, []byte(configDefaultContent), 0644)
}

func AddToGitignore() bool {
	existing, err := os.ReadFile(".gitignore")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false
	}

	if !strings.Contains(string(existing), gitignoreContent) {
		file, err := os.OpenFile(".gitignore", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
		if err != nil {
			return false
		}

		_, err = file.WriteString(gitignoreContent)
		if err != nil {
			return false
		}

		file.Close()
		return true
	}
	return true
}

func Get(key string) (string, bool) {
	if !loaded {
		if success := load(); !success {
			return "", false
		}
	}

	entry, ok := data[key]
	return entry, ok
}

func load() bool {
	content, err := os.ReadFile(configFileName)
	if err != nil {
		return false
	}

	contentStr := string(content)
	lines := strings.Split(contentStr, "\n")

	for _, line := range lines {
		parts := strings.Split(line, "=")
		if len(parts) != 2 {
			continue
		}

		valueCleaned := strings.TrimSpace(parts[1])
		if valueCleaned == "" {
			continue
		}

		data[parts[0]] = strings.TrimSpace(parts[1])
	}

	return true
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}
