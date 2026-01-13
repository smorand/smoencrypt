package cli

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"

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
	workers        int    // -P flag value, 0 means auto-detect
	workersSet     bool   // true if -P was explicitly provided
	workersError   string // non-empty if -P had an invalid value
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
		case "-P":
			// -P requires a numeric value (the next argument)
			opts.workersSet = true
			if i+1 < len(args) {
				val := args[i+1]
				n, err := strconv.Atoi(val)
				if err != nil {
					opts.workersError = fmt.Sprintf("invalid value for -P: %s (must be a positive integer)", val)
				} else if n <= 0 {
					opts.workersError = fmt.Sprintf("invalid value for -P: %d (must be a positive integer)", n)
				} else {
					opts.workers = n
				}
				skipNext = true
			} else {
				opts.workersError = "-P requires a value"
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

	// Check for -P validation errors
	if opts.workersError != "" {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %s\n", opts.workersError)
		return 1
	}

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

	// Determine number of workers
	workers := opts.workers
	if workers == 0 {
		// Auto-detect: use number of CPU cores, but cap at file count
		workers = runtime.NumCPU()
	}
	// Cap workers to number of files (no point in more workers than files)
	if workers > len(opts.files) {
		workers = len(opts.files)
	}

	// Process files (parallel if multiple files, sequential otherwise)
	hasErrors := processFilesParallel(opts.files, pass, opts.keep, opts.overwrite, processFunc, workers)

	if hasErrors {
		return 1
	}
	return 0
}

// fileResult holds the result of processing a file.
type fileResult struct {
	file string
	err  error
}

// processFilesParallel processes files using a worker pool.
// Returns true if any errors occurred.
func processFilesParallel(files []string, passphrase []byte, keep, overwrite bool, processFunc func(string, []byte, bool, bool) error, workers int) bool {
	if workers == 1 || len(files) == 1 {
		// Sequential processing
		hasErrors := false
		for _, file := range files {
			if err := processFunc(file, passphrase, keep, overwrite); err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "Error: %s: %v\n", file, err)
				hasErrors = true
			}
		}
		return hasErrors
	}

	// Parallel processing with worker pool
	fileChan := make(chan string, len(files))
	resultChan := make(chan fileResult, len(files))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range fileChan {
				err := processFunc(file, passphrase, keep, overwrite)
				resultChan <- fileResult{file: file, err: err}
			}
		}()
	}

	// Send files to workers
	for _, file := range files {
		fileChan <- file
	}
	close(fileChan)

	// Wait for workers to finish, then close results
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect and report errors
	hasErrors := false
	for result := range resultChan {
		if result.err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %s: %v\n", result.file, result.err)
			hasErrors = true
		}
	}

	return hasErrors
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
