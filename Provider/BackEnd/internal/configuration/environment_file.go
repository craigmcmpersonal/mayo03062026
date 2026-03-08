package configuration

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

const ENVIRONMENT_FILE_NAME = ".env"

func loadEnvironmentFile(filePath string) error {
	_, statError := os.Stat(filePath)
	if os.IsNotExist(statError) {
		return nil
	}

	fileContents, readError := os.ReadFile(filePath)
	if readError != nil {
		return fmt.Errorf("failed to read environment file %s: %w", filePath, readError)
	}

	scanner := bufio.NewScanner(bytes.NewReader(fileContents))
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		equalsIndex := strings.Index(line, "=")
		if equalsIndex < 0 {
			return fmt.Errorf("malformed line %d in environment file %s: no '=' found", lineNumber, filePath)
		}

		key := strings.TrimSpace(line[:equalsIndex])
		value := strings.TrimSpace(line[equalsIndex+1:])
		value = stripSurroundingQuotes(value)

		existingValue := os.Getenv(key)
		if existingValue != "" {
			continue
		}

		setError := os.Setenv(key, value)
		if setError != nil {
			return fmt.Errorf("failed to set environment variable %s: %w", key, setError)
		}
	}

	result := scanner.Err()
	return result
}

func stripSurroundingQuotes(value string) string {
	valueLength := len(value)
	if valueLength < 2 {
		return value
	}

	firstCharacter := value[0]
	lastCharacter := value[valueLength-1]
	isDoubleQuoted := firstCharacter == '"' && lastCharacter == '"'
	isSingleQuoted := firstCharacter == '\'' && lastCharacter == '\''

	if isDoubleQuoted || isSingleQuoted {
		result := value[1 : valueLength-1]
		return result
	}

	return value
}
