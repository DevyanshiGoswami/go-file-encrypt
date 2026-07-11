package main

import (
	"bytes"
	"fmt"
	"os"

	"go-file-encrypt/filecrypt"
)

func main() {

	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	function := os.Args[1]

	switch function {
	case "help":
		printHelp()
	case "encrypt":
		encryptHandle()
	case "decrypt":
		decryptHandle()
	default:
		fmt.Println("Run CryptoGo encrypt <file> or CryptoGo decrypt <file>")
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("CryptoGo")
	fmt.Println("Simple file encrypter")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  CryptoGo encrypt <file>")
	fmt.Println("  CryptoGo decrypt <file>")
}

func encryptHandle() {

	if len(os.Args) < 3 {
		fmt.Println("Missing file path.")
		os.Exit(1)
	}

	file := os.Args[2]

	if !validateFile(file) {
		fmt.Println("File not found.")
		os.Exit(1)
	}

	password := getPassword()

	fmt.Println("\nEncrypting...")
	filecrypt.Encrypt(file, password)
	fmt.Println("✅ File successfully protected.")
}

func decryptHandle() {

	if len(os.Args) < 3 {
		fmt.Println("Missing file path.")
		os.Exit(1)
	}

	file := os.Args[2]

	if !validateFile(file) {
		fmt.Println("File not found.")
		os.Exit(1)
	}

	var pass string

	fmt.Print("Enter password: ")
	fmt.Scanln(&pass)

	fmt.Println("\nDecrypting...")
	filecrypt.Decrypt(file, []byte(pass))
	fmt.Println("✅ File successfully decrypted.")
}

func getPassword() []byte {

	for {

		var pass1 string
		var pass2 string

		fmt.Print("Enter password: ")
		fmt.Scanln(&pass1)

		fmt.Print("Confirm password: ")
		fmt.Scanln(&pass2)

		if validatePassword([]byte(pass1), []byte(pass2)) {
			return []byte(pass1)
		}
	}
}

func validatePassword(password1 []byte, password2 []byte) bool {

	if len(password1) == 0 {
		fmt.Println("❌ Password cannot be empty.")
		return false
	}

	if len(password1) < 8 {
		fmt.Println("❌ Password must be at least 8 characters.")
		return false
	}

	if !bytes.Equal(password1, password2) {
		fmt.Println("❌ Passwords do not match.")
		return false
	}

	return true
}

func validateFile(file string) bool {

	_, err := os.Stat(file)
	return err == nil
}