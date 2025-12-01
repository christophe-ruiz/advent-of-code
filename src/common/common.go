package common

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

// GetSessionCookie retrieves the session cookie value from a `.env` file.
//
// This function reads the `.env` file line by line, searching for a line that starts with "SESSION=".
// If such a line is found, it extracts and returns the value after "SESSION=".
//
// Returns:
// - string: The session cookie value if found.
// - error: An error if the `.env` file cannot be opened, read, or if the "SESSION" key is not found.
//
// Example usage:
//
//	sessionCookie, err := common.GetSessionCookie()
//	if err != nil {
//	    log.Fatalf("Failed to get session cookie: %v", err)
//	}
//	fmt.Println("Session Cookie:", sessionCookie)
func GetSessionCookie() (string, error) {
	file, err := os.Open(".env") // Open the `.env` file for reading.
	if err != nil {
		return "", err // Return an error if the file cannot be opened.
	}

	// Ensure the file is closed after the function completes.
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Println("failed to close .env file: ", err)
		}
	}(file)

	// Create a scanner to read the file line by line.
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()                   // Read the current line.
		if strings.HasPrefix(line, "SESSION=") { // Check if the line starts with "SESSION=".
			return strings.TrimPrefix(line, "SESSION="), nil // Extract and return the session value.
		}
	}
	// Check for errors that occurred during scanning.
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading .env file: %w", err)
	}

	// Return an error if "SESSION" is not found in the file.
	return "", errors.New("SESSION not found in .env")
}
