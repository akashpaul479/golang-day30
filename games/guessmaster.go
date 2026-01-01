package games

import (
	"fmt"
	"math/rand"
	"time"
)

func Guessmaster() {
	rand.Seed(time.Now().UnixNano())

	secret := rand.Intn(100) + 1 //random number
	attempts := 5

	fmt.Println("Welcome to guess master!")
	fmt.Println("Iam thinking a numbr between 1 to 100.")
	fmt.Printf("you have %d attempts. Good luck!\n\n", attempts)

	// Loops for attempts
	for i := 1; i <= attempts; i++ {
		var guess int
		fmt.Printf("Attempt %d:,Enter your guess: \n", i)
		fmt.Scan(&guess)

		if guess == secret {
			fmt.Println("You gussed the correct number!")
		} else if guess < secret {
			fmt.Println("Too low!")
		} else {
			fmt.Println("Too high!")
		}
		remaning := attempts - i
		if remaning > 0 {
			fmt.Printf("You have %d attempts left.\n\n", remaning)
		} else {
			fmt.Println("Game over")
			fmt.Printf("The number was %d.\n", secret)
		}

	}
}
