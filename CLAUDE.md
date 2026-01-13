# smoencrypt - AI Development Guide

## Project Overview

smoencrypt is a Go CLI tool for AES-256-CBC file encryption compatible with OpenSSL.

## Project Structure

```
smoencrypt/
├── Makefile              # Build automation
├── README.md             # User documentation
├── CLAUDE.md             # AI development guide (this file)
├── go.mod                # Go module definition
├── go.sum                # Dependency checksums
├── cmd/
│   └── smoencrypt/
│       └── main.go       # Entry point (minimal logic)
└── internal/
    ├── cli/
    │   └── cli.go        # CLI implementation and file operations
    ├── crypto/
    │   └── crypto.go     # AES-256-CBC encryption/decryption
    └── passphrase/
        └── passphrase.go # Passphrase reading (terminal and stdin)
```

## Build Commands

```bash
make build            # Build binary for current platform (bin/smoencrypt-<platform>)
make build-all        # Build for all platforms + create launcher script
make run              # Build and run (use ARGS='...' for arguments)
make rebuild          # Clean all and rebuild from scratch
make install          # Install current platform binary to /usr/local/bin (or TARGET)
make install-launcher # Install launcher script with all platform binaries
make uninstall        # Remove installed binaries
make clean            # Remove build artifacts
make clean-all        # Remove build artifacts, go.mod, and go.sum
make test             # Run tests
make fmt              # Format code
make vet              # Run go vet
make lint             # Run golangci-lint (falls back to vet if not installed)
make check            # Run all checks (fmt, vet, lint, test)
make list-commands    # List available commands (for multi-command projects)
make info             # Show current platform and project information
make help             # Show all available targets with examples
```

## Key Implementation Details

### Encryption Specification
- Algorithm: AES-256-CBC
- Key Derivation: PBKDF2 with SHA-256
- Iterations: 100,000
- Salt: 8 bytes random, stored in file header
- File format: "Salted__" (8 bytes) + salt (8 bytes) + ciphertext

### CLI Argument Parsing
- Flags can appear anywhere in the argument list (before, after, or between files)
- Custom `parseArgs()` function handles this (Go's `flag` package requires flags before positional args)
- The `options` struct holds parsed flags and file list
- Files with `.aes` extension are encrypted files

### Behavior
- Default: encrypt mode, removes source file after success
- `-d`: decrypt mode (implemented)
- `-k`: keep source file after operation (implemented)
- `-p <file>`: read passphrase from file (implemented)
- `-w`: overwrite existing destination files (implemented)
- `-P <n>`: parallel workers (implemented)

### Parallel Processing
- Multiple files are processed in parallel by default using `runtime.NumCPU()` workers
- Worker count is capped at the number of files (no idle workers)
- `-P 1` forces sequential processing
- Worker pool pattern: channels for file distribution, goroutines for processing
- `sync.WaitGroup` for worker synchronization
- All errors are collected and reported; exit code is non-zero if any file fails

## Testing Notes

- Test with `./smoencrypt` binary after `make build`
- OpenSSL compatibility tests require `openssl` command available
- Test files should be cleaned up after tests

### OpenSSL Compatibility Verification

Encrypt with smoencrypt, decrypt with OpenSSL:
```bash
echo "pass" > pass.txt
./smoencrypt -k -p pass.txt file.txt
openssl enc -d -aes-256-cbc -pbkdf2 -iter 100000 -in file.txt.aes -out file_dec.txt -pass file:pass.txt
```

Encrypt with OpenSSL, decrypt with smoencrypt:
```bash
openssl enc -aes-256-cbc -pbkdf2 -iter 100000 -salt -in file.txt -out file.txt.aes -pass file:pass.txt
./smoencrypt -d -k -p pass.txt file.txt.aes
```

Key compatibility points:
- PBKDF2 with SHA-256 and 100,000 iterations (must match OpenSSL parameters)
- "Salted__" header format (hex: 53616c7465645f5f)
- 8-byte random salt after header
- PKCS7 padding for block alignment

## Code Style

- Follow Go idioms (see golang skill)
- Use `internal/` for all implementation code
- Entry point in `cmd/` is minimal (just wiring)
- Error messages should be user-friendly

## Dependencies

- `golang.org/x/crypto` for PBKDF2 key derivation
- `golang.org/x/term` for secure passphrase input (no echo)

## Internal Packages

### internal/crypto
- `Encrypt(plaintext, passphrase)` - Returns OpenSSL-compatible ciphertext
- `Decrypt(ciphertext, passphrase)` - Decrypts OpenSSL-compatible ciphertext
- Uses PBKDF2 with SHA-256 for key derivation
- PKCS7 padding for AES block alignment

### internal/passphrase
- `ReadFromTerminal(prompt)` - Reads passphrase with echo disabled
- Falls back to stdin reading for piped input
- `ReadFromFile(path)` - Reads passphrase from file, trims whitespace

### internal/cli
- Main CLI logic: argument parsing, file validation, encryption/decryption orchestration
- `parseArgs(args)` - Custom argument parser supporting flags anywhere
- `options` struct - Holds parsed flags (decrypt, keep, overwrite, passphraseFile, workers) and file list
- `validateFileForEncryption(path, overwrite)` - Pre-validates files before passphrase prompt
- `validateFileForDecryption(path, overwrite)` - Validates .aes files for decryption
- `encryptFile(path, passphrase, keep, overwrite)` - Encrypts single file to .aes, removes source unless keep=true
- `decryptFile(path, passphrase, keep, overwrite)` - Decrypts .aes file to original name, removes source unless keep=true
- `processFilesParallel(files, passphrase, keep, overwrite, processFunc, workers)` - Worker pool for parallel file processing
