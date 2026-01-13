# smoencrypt

A command-line file encryption tool using AES-256-CBC with PBKDF2 key derivation. Fully compatible with OpenSSL encryption format.

## Features

- AES-256-CBC encryption with PBKDF2 key derivation (SHA-256, 100,000 iterations)
- OpenSSL-compatible file format (can decrypt files encrypted with OpenSSL and vice versa)
- Multi-file support with parallel processing
- Interactive passphrase input (no echo) or file-based passphrase
- Automatic source file removal after successful operation (optional)

## Installation

### From source

```bash
# Clone the repository
git clone https://github.com/seb-music/smoencrypt.git
cd smoencrypt

# Build
make build

# Install system-wide (optional)
make install
```

## Usage

```bash
# Encrypt a file (creates file.txt.aes)
smoencrypt file.txt

# Decrypt a file (creates file.txt from file.txt.aes)
smoencrypt -d file.txt.aes

# Flags can appear anywhere in the argument list
smoencrypt file.txt.aes -d
smoencrypt file1.txt.aes -d file2.txt.aes

# Encrypt multiple files
smoencrypt file1.txt file2.txt file3.txt

# Keep source file after operation
smoencrypt -k file.txt

# Use passphrase from file
smoencrypt -p passphrase.txt file.txt

# Overwrite existing destination
smoencrypt -w file.txt

# Parallel processing with specific worker count
smoencrypt -P 4 file1.txt file2.txt file3.txt file4.txt
```

## Options

| Option | Description |
|--------|-------------|
| `-h`, `--help` | Show help message |
| `--version` | Show version information |
| `-d` | Decrypt mode (default is encrypt) |
| `-k` | Keep source file after operation |
| `-p <file>` | Read passphrase from file |
| `-w` | Overwrite existing destination files |
| `-P <n>` | Use n parallel workers (default: auto) |

## OpenSSL Compatibility

smoencrypt is fully compatible with OpenSSL's AES-256-CBC encryption using PBKDF2 key derivation.

**Tested scenarios:**
- Text files, binary files, empty files
- Large files (10MB+)
- Unicode content (CJK, emojis, Arabic, etc.)
- Special character passphrases

Files encrypted with smoencrypt can be decrypted with OpenSSL:

```bash
# Decrypt a smoencrypt file with OpenSSL
openssl enc -d -aes-256-cbc -pbkdf2 -iter 100000 -in file.txt.aes -out file.txt -pass file:pass.txt
```

Files encrypted with OpenSSL can be decrypted with smoencrypt:

```bash
# Encrypt with OpenSSL
openssl enc -aes-256-cbc -pbkdf2 -iter 100000 -salt -in file.txt -out file.txt.aes -pass file:pass.txt

# Decrypt with smoencrypt
smoencrypt -d -p pass.txt file.txt.aes
```

**Technical details:**
- Algorithm: AES-256-CBC
- Key derivation: PBKDF2 with SHA-256, 100,000 iterations
- File format: "Salted__" header + 8-byte salt + ciphertext

## Development

```bash
# Build
make build

# Run tests
make test

# Format code
make fmt

# Run all checks
make check

# Clean build artifacts
make clean
```

## License

MIT License
