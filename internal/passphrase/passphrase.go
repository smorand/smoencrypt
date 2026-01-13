package passphrase

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

var (
	// ErrEmptyPassphrase indicates an empty passphrase was provided
	ErrEmptyPassphrase = errors.New("passphrase cannot be empty")
)

// ReadFromTerminal reads a passphrase from the terminal with echo disabled.
// Falls back to reading from stdin if terminal is not available (piped input).
func ReadFromTerminal(prompt string) ([]byte, error) {
	fmt.Fprint(os.Stderr, prompt)

	// Check if stdin is a terminal
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		// Read with echo disabled
		pass, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr) // Print newline after password entry
		if err != nil {
			return nil, fmt.Errorf("failed to read passphrase: %w", err)
		}
		if len(pass) == 0 {
			return nil, ErrEmptyPassphrase
		}
		return pass, nil
	}

	// Fall back to reading from stdin (piped input)
	reader := bufio.NewReader(os.Stdin)
	pass, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read passphrase: %w", err)
	}

	// Trim newline
	pass = trimNewline(pass)
	if len(pass) == 0 {
		return nil, ErrEmptyPassphrase
	}

	return []byte(pass), nil
}

// trimNewline removes trailing CR and/or LF from a string.
func trimNewline(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
