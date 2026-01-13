package cli

import (
	"fmt"
	"os"
)

const (
	// Version is the current version of smoencrypt
	Version = "0.1.0"

	// AppName is the name of the application
	AppName = "smoencrypt"
)

// Run executes the CLI with the given arguments and returns an exit code.
func Run(args []string) int {
	if len(args) == 0 {
		printUsageHint()
		return 1
	}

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

	// No recognized flags or files provided without valid command
	printUsageHint()
	return 1
}

func printHelp() {
	fmt.Fprintf(os.Stdout, `%s - AES-256-CBC file encryption tool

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

`, AppName, AppName, AppName, AppName, AppName)
}

func printVersion() {
	fmt.Fprintf(os.Stdout, "%s version %s\n", AppName, Version)
}

func printUsageHint() {
	fmt.Fprintf(os.Stderr, "Usage: %s [options] <file>...\nTry '%s --help' for more information.\n", AppName, AppName)
}
