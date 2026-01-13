package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	// SaltSize is the size of the salt in bytes
	SaltSize = 8

	// KeySize is the AES-256 key size in bytes
	KeySize = 32

	// IVSize is the AES block size (IV size) in bytes
	IVSize = aes.BlockSize

	// PBKDF2Iterations is the number of iterations for key derivation
	PBKDF2Iterations = 100000

	// SaltedPrefix is the OpenSSL "Salted__" magic header
	SaltedPrefix = "Salted__"
)

var (
	// ErrInvalidCiphertext indicates the ciphertext is malformed or too short
	ErrInvalidCiphertext = errors.New("invalid ciphertext")

	// ErrInvalidSaltedHeader indicates missing or invalid "Salted__" header
	ErrInvalidSaltedHeader = errors.New("invalid salted header: expected 'Salted__' prefix")

	// ErrInvalidPadding indicates invalid PKCS7 padding
	ErrInvalidPadding = errors.New("invalid PKCS7 padding")
)

// deriveKeyAndIV derives the encryption key and IV from passphrase and salt
// using PBKDF2 with SHA-256, compatible with OpenSSL.
func deriveKeyAndIV(passphrase, salt []byte) (key, iv []byte) {
	// Derive key + IV together (32 + 16 = 48 bytes)
	derived := pbkdf2.Key(passphrase, salt, PBKDF2Iterations, KeySize+IVSize, sha256.New)
	return derived[:KeySize], derived[KeySize:]
}

// pkcs7Pad pads data to a multiple of blockSize using PKCS7 padding.
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padBytes := make([]byte, padding)
	for i := range padBytes {
		padBytes[i] = byte(padding)
	}
	return append(data, padBytes...)
}

// pkcs7Unpad removes PKCS7 padding from data.
func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrInvalidPadding
	}

	padding := int(data[len(data)-1])
	if padding == 0 || padding > aes.BlockSize || padding > len(data) {
		return nil, ErrInvalidPadding
	}

	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, ErrInvalidPadding
		}
	}

	return data[:len(data)-padding], nil
}

// Encrypt encrypts plaintext using AES-256-CBC with PBKDF2 key derivation.
// Returns ciphertext in OpenSSL-compatible format: "Salted__" + salt + encrypted_data
func Encrypt(plaintext, passphrase []byte) ([]byte, error) {
	// Generate random salt
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key and IV
	key, iv := deriveKeyAndIV(passphrase, salt)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Pad plaintext
	padded := pkcs7Pad(plaintext, aes.BlockSize)

	// Encrypt
	ciphertext := make([]byte, len(padded))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, padded)

	// Build result: "Salted__" + salt + ciphertext
	result := make([]byte, len(SaltedPrefix)+SaltSize+len(ciphertext))
	copy(result, SaltedPrefix)
	copy(result[len(SaltedPrefix):], salt)
	copy(result[len(SaltedPrefix)+SaltSize:], ciphertext)

	return result, nil
}

// Decrypt decrypts ciphertext using AES-256-CBC with PBKDF2 key derivation.
// Expects OpenSSL-compatible format: "Salted__" + salt + encrypted_data
func Decrypt(ciphertext, passphrase []byte) ([]byte, error) {
	minLen := len(SaltedPrefix) + SaltSize + aes.BlockSize
	if len(ciphertext) < minLen {
		return nil, ErrInvalidCiphertext
	}

	// Check "Salted__" header
	if string(ciphertext[:len(SaltedPrefix)]) != SaltedPrefix {
		return nil, ErrInvalidSaltedHeader
	}

	// Extract salt and encrypted data
	salt := ciphertext[len(SaltedPrefix) : len(SaltedPrefix)+SaltSize]
	encrypted := ciphertext[len(SaltedPrefix)+SaltSize:]

	// Verify encrypted data length is multiple of block size
	if len(encrypted)%aes.BlockSize != 0 {
		return nil, ErrInvalidCiphertext
	}

	// Derive key and IV
	key, iv := deriveKeyAndIV(passphrase, salt)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Decrypt
	plaintext := make([]byte, len(encrypted))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plaintext, encrypted)

	// Remove padding
	return pkcs7Unpad(plaintext)
}
