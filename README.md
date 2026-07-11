# 🔐 Secure File Encryptor (Go)

A lightweight and secure command-line application written in **Go** that encrypts and decrypts files using password-based encryption. The project uses **AES-256-GCM** for authenticated encryption and **PBKDF2** for secure key derivation, ensuring that files remain protected with a user-provided password.

---

## 🚀 Features

- 🔒 AES-256-GCM authenticated encryption
- 🔑 Password-based key generation using PBKDF2
- 📁 Encrypt any type of file
- 🔓 Decrypt files using the correct password
- 🖥️ Simple command-line interface
- ⚡ Fast and lightweight implementation
- 💻 Cross-platform (Windows, Linux, macOS)

---

## 🛠️ Technologies Used

- Go (Golang)
- AES-256-GCM
- PBKDF2
- Go Standard Library
- golang.org/x/crypto

---

## 📂 Project Structure

```
SecureFileEncryptor/
│
├── filecrypt/
│   └── filecrypt.go
│
├── main.go
├── go.mod
├── go.sum
└── README.md
```

---

## ⚙️ Installation

### Clone the repository

```bash
git clone https://github.com/DevyanshiGoswami/go-file-encrypt.git
```

### Navigate to the project

```bash
cd go-file-encrypt
```

### Install dependencies

```bash
go mod tidy
```

---

## ▶️ Usage

### Encrypt a file

```bash
go run . encrypt example.png
```

The program will prompt you to enter and confirm a password before encrypting the file.

---

### Decrypt a file

```bash
go run . decrypt example.png
```

Enter the same password that was used during encryption.

---

## 🔒 Encryption Workflow

1. User selects a file.
2. User enters a secure password.
3. A cryptographic key is generated using PBKDF2.
4. AES-256-GCM encrypts the file.
5. The encrypted data replaces the original file.
6. During decryption, the same password regenerates the encryption key.
7. If the password is correct, the original file is restored.

---

## 📸 Example

Encrypting a file

```text
> go run . encrypt image.png

Enter password:
Confirm password:

Encrypting...

✅ File successfully protected.
```

Decrypting

```text
> go run . decrypt image.png

Enter password:

Decrypting...

✅ File successfully decrypted.
```

---

## 📌 Applications

- Protect confidential documents
- Secure personal images
- Encrypt project files
- Store sensitive data safely
- Learn modern cryptography concepts in Go

---

## 👨‍💻 Author

**Devyanshi Goswami**

B.Tech Computer Engineering

Python | Java | Go | Spring Boot | PostgreSQL

---

## ⭐ Support

If you found this project useful, consider giving it a ⭐ on GitHub.
