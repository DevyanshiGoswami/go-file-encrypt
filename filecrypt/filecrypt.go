package filecrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/pbkdf2"
)

const (
	saltSize = 16
	nonceSize = 12
	keySize = 32
	iterations = 100000
)

func Encrypt(source string, password []byte) {

	plaintext, err := os.ReadFile(source)
	if err != nil {
		panic(err)
	}

	// Generate random salt
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		panic(err)
	}

	// Generate key
	key := pbkdf2.Key(password, salt, iterations, keySize, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	// Generate nonce
	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		panic(err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	/*
		File Format

		+----------------+----------------+----------------+
		| 16-byte Salt   | 12-byte Nonce  | Ciphertext     |
		+----------------+----------------+----------------+
	*/

	output := append(salt, nonce...)
	output = append(output, ciphertext...)

	err = os.WriteFile(source, output, 0644)
	if err != nil {
		panic(err)
	}
}

func Decrypt(source string, password []byte) {

	data, err := os.ReadFile(source)
	if err != nil {
		panic(err)
	}

	if len(data) < saltSize+nonceSize {
		panic("invalid encrypted file")
	}

	salt := data[:saltSize]
	nonce := data[saltSize : saltSize+nonceSize]
	ciphertext := data[saltSize+nonceSize:]

	key := pbkdf2.Key(password, salt, iterations, keySize, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		panic(fmt.Errorf("wrong password or corrupted file"))
	}

	err = os.WriteFile(source, plaintext, 0644)
	if err != nil {
		panic(err)
	}
}