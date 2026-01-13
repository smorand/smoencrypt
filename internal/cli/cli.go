package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/seb-music/smoencrypt/internal/crypto"
	"github.com/seb-music/smoencrypt/internal/passphrase"
)

const (
	// Version is the current version of smoencrypt
	Version = "0.1.0"

	// AppName is the name of the application
	AppName = "smoencrypt"

	// EncryptedExtension is the file extension for encrypted files
	EncryptedExtension = ".aes"
)

// options holds parsed command-line options.
type options struct {
	decrypt        bool
	keep           bool
	overwrite      bool
	passphraseFile string
	files          []string
}

// parseArgs parses command-line arguments, supporting flags in any position.
func parseArgs(args []string) options {
	var opts options
	skipNext := false
	for i, arg := range args {
		if skipNext {
			skipNext = false
			continue
		}
		switch arg {
		case "-d":
			opts.decrypt = true
		case "-k":
			opts.keep = true
		case "-w":
			opts.overwrite = true
		case "-p":
			// -p requires a value (the next argument)
			if i+1 < len(args) {
				opts.passphraseFile = args[i+1]
				skipNext = true
			}
		default:
			if !strings.HasPrefix(arg, "-") {
				opts.files = append(opts.files, arg)
			}
		}
	}
	return opts
}

// Run executes the CLI with the given arguments and returns an exit code.
func Run(args []string) int {
	if len(args) == 0 {
		printUsageHint()
		return 1
	}

	// Check for help/version flags first
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			printHelp()
			return 0
		case "--version":
			printVersion()
			return 0
		}
	}

	// Parse arguments
	opts := parseArgs(args)
	if len(opts.files) == 0 {
		printUsageHint()
		return 1
	}

	// Select validation function based on mode
	validateFunc := validateFileForEncryption
	if opts.decrypt {
		validateFunc = validateFileForDecryption
	}

	// Validate files before asking for passphrase
	var validationErrors []error
	for _, file := range opts.files {
		if err := validateFunc(file, opts.overwrite); err != nil {
			validationErrors = append(validationErrors, fmt.Errorf("%s: %w", file, err))
		}
	}

	// If all files have validation errors, report and exit
	if len(validationErrors) == len(opts.files) {
		for _, err := range validationErrors {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return 1
	}

	// Get passphrase
	var pass []byte
	var err error
	if opts.passphraseFile != "" {
		pass, err = passphrase.ReadFromFile(opts.passphraseFile)
	} else {
		pass, err = passphrase.ReadFromTerminal("Enter passphrase: ")
	}
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	// Select processing function based on mode
	processFunc := encryptFile
	if opts.decrypt {
		processFunc = decryptFile
	}

	// Process each file
	hasErrors := false
	for _, file := range opts.files {
		if err := processFunc(file, pass, opts.keep, opts.overwrite); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %s: %v\n", file, err)
			hasErrors = true
		}
	}

	if hasErrors {
		return 1
	}
	return 0
}

// validateFileForEncryption checks if a file can be encrypted.
func validateFileForEncryption(path string, overwrite bool) error {
	// Check if file has .aes extension
	if strings.HasSuffix(strings.ToLower(path), EncryptedExtension) {
		return fmt.Errorf("cannot encrypt file with %s extension (already encrypted)", EncryptedExtension)
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("file not found")
	} else if err != nil {
		return fmt.Errorf("cannot access file: %w", err)
	}

	// Check if destination already exists (unless overwrite is enabled)
	if !overwrite {
		destPath := path + EncryptedExtension
		if _, err := os.Stat(destPath); err == nil {
			return fmt.Errorf("destination file %s already exists (use -w to overwrite)", destPath)
		}
	}

	return nil
}

// validateFileForDecryption checks if a file can be decrypted.
func validateFileForDecryption(path string, overwrite bool) error {
	// Check if file has .aes extension
	if !strings.HasSuffix(strings.ToLower(path), EncryptedExtension) {
		return fmt.Errorf("cannot decrypt file without %s extension", EncryptedExtension)
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("file not found")
	} else if err != nil {
		return fmt.Errorf("cannot access file: %w", err)
	}

	// Check if destination already exists (unless overwrite is enabled)
	if !overwrite {
		destPath := strings.TrimSuffix(path, EncryptedExtension)
		if _, err := os.Stat(destPath); err == nil {
			return fmt.Errorf("destination file %s already exists (use -w to overwrite)", destPath)
		}
	}

	return nil
}

// encryptFile encrypts a single file.
func encryptFile(path string, passphrase []byte, keep, overwrite bool) error {
	// Validate file
	if err := validateFileForEncryption(path, overwrite); err != nil {
		return err
	}

	// Read source file
	plaintext, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Encrypt
	ciphertext, err := crypto.Encrypt(plaintext, passphrase)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	// Write encrypted file
	destPath := path + EncryptedExtension
	if err := os.WriteFile(destPath, ciphertext, 0600); err != nil {
		return fmt.Errorf("failed to write encrypted file: %w", err)
	}

	// Remove source file unless -k flag is set
	if !keep {
		if err := os.Remove(path); err != nil {
			// Don't fail if we can't remove, just warn
			_, _ = fmt.Fprintf(os.Stderr, "Warning: could not remove source file %s: %v\n", path, err)
		}
	}

	return nil
}

// decryptFile decrypts a single file.
func decryptFile(path string, passphrase []byte, keep, overwrite bool) error {
	// Validate file
	if err := validateFileForDecryption(path, overwrite); err != nil {
		return err
	}

	// Read encrypted file
	ciphertext, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Decrypt
	plaintext, err := crypto.Decrypt(ciphertext, passphrase)
	if err != nil {
		return fmt.Errorf("decryption failed: %w", err)
	}

	// Write decrypted file
	destPath := strings.TrimSuffix(path, EncryptedExtension)
	if err := os.WriteFile(destPath, plaintext, 0600); err != nil {
		return fmt.Errorf("failed to write decrypted file: %w", err)
	}

	// Remove source file unless -k flag is set
	if !keep {
		if err := os.Remove(path); err != nil {
			// Don't fail if we can't remove, just warn
			_, _ = fmt.Fprintf(os.Stderr, "Warning: could not remove source file %s: %v\n", path, err)
		}
	}

	return nil
}

func printHelp() {
	_, _ = fmt.Fprintf(os.Stdout, `%s - AES-256-CBC file encryption tool

Usage:
  %s [options] <file>...

Description:
  Encrypt or decrypt files using AES-256-CBC with PBKDF2 key derivation.
  Compatible with OpenSSL encryption format.

Options:
  -h, --help     Show this help message and exit
  --version      Show version information and exit
  -d             Decrypt mode (default is encrypt)
  -k             Keep source file after operation
  -p <file>      Read passphrase from file
  -w             Overwrite existing destination files
  -P <n>         Use n parallel workers (default: auto)

Examples:
  %s secret.txt              Encrypt secret.txt to secret.txt.aes
  %s -d secret.txt.aes       Decrypt secret.txt.aes to secret.txt
  %s -k -p pass.txt doc.txt  Encrypt doc.txt, keep original, use passphrase file

File Format:
  Encrypted files use the OpenSSL-compatible format:
  - Header: "Salted__" (8 bytes)
  - Salt: 8 random bytes
  - Ciphertext: AES-256-CBC encrypted data with PKCS7 padding

`, AppName, AppName, AppName, AppName, AppName)
}

func printVersion() {
	_, _ = fmt.Fprintf(os.Stdout, "%s version %s\n", AppName, Version)
}

func printUsageHint() {
	_, _ = fmt.Fprintf(os.Stderr, "Usage: %s [options] <file>...\nTry '%s --help' for more information.\n", AppName, AppName)
}
