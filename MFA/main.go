package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Username     string
	PasswordHash string
}

var users = make(map[string]User)

var otps = make(map[string]string)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n1. Register")
		fmt.Println("2. Login")
		fmt.Println("3. Exit")
		fmt.Print("Choose option: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			registerUser(reader)
		case "2":
			loginUser(reader)
		case "3":
			fmt.Println("Thank You...")
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}

func registerUser(reader *bufio.Reader) {
	fmt.Print("Enter username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Enter password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if username == "" || password == "" {
		fmt.Println("Username and password required")
		return
	}

	if _, exists := users[username]; exists {
		fmt.Println("User already exists")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Error hashing password")
		return
	}

	users[username] = User{
		Username:     username,
		PasswordHash: string(hash),
	}

	fmt.Println("Registration successful")
}

// Login user with OTP
func loginUser(reader *bufio.Reader) {
	fmt.Print("Enter username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Enter password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	user, exists := users[username]
	if !exists {
		fmt.Println("Invalid credentials")
		return
	}

	// Verify password
	err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		fmt.Println("Invalid credentials")
		return
	}

	// Generate OTP
	otp := generateOTP()
	otps[username] = otp

	fmt.Println("OTP ", otp)

	fmt.Print("Enter OTP: ")
	inputOTP, _ := reader.ReadString('\n')
	inputOTP = strings.TrimSpace(inputOTP)

	if otps[username] != inputOTP {
		fmt.Println("Invalid OTP")
		return
	}

	delete(otps, username)
	fmt.Println("Login Successful")
}

// Generate 6-digit OTP
func generateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(900000)+100000)
}
