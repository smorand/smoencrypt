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
make build      # Build binary (creates ./smoencrypt symlink)
make test       # Run tests
make clean      # Remove build artifacts
make check      # Run fmt, vet, lint, test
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
- This requires custom argument parsing since Go's `flag` package doesn't support this
- Files with `.aes` extension are encrypted files

### Behavior
- Default: encrypt mode, removes source file after success
- `-d`: decrypt mode
- `-k`: keep source file
- `-p <file>`: read passphrase from file (trimmed)
- `-w`: overwrite existing destination
- `-P <n>`: parallel workers

## Testing Notes

- Test with `./smoencrypt` binary after `make build`
- OpenSSL compatibility tests require `openssl` command available
- Test files should be cleaned up after tests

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

### internal/cli
- Main CLI logic: argument parsing, file validation, encryption orchestration
- `extractFiles(args)` - Extracts file paths from mixed args
- `validateFileForEncryption(path)` - Pre-validates files before passphrase prompt
- `encryptFile(path, passphrase)` - Encrypts single file
