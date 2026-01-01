package games

import (
	"fmt"
	"strings"
)

func Emailpolice() {
	var email string
	fmt.Println("Welcome to Email police!")
	fmt.Println("Enter your email:")
	fmt.Scan(&email)

	if strings.TrimSpace(email) == "" {
		fmt.Println("Empty email, please enter a email!")
		return
	}
	if !strings.HasPrefix(email, "@gmail.com") {
		fmt.Println("email must contains @gmail.com to validate!")
		return
	}
	prefix := strings.TrimSuffix(email, "@gmail.com")
	if prefix == "" {
		fmt.Println("email must contains suffix to validate!")
		return
	}
	// if !strings.Contains(email, "@") {
	// 	fmt.Println("email must contains @ ")
	// 	return
	// }
	if strings.Contains(email, " ") {
		fmt.Println("email is not valid it comtains spaces!")
		return
	}
	// if all checks pass
	fmt.Println("Email approved!")
}
