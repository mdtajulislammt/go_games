package game

import (
	"fmt"
	"math/rand"
	"time"
)

func Start() {
	rand.Seed(time.Now().UnixNano())

	secret := rand.Intn(20) + 1 
	attempts := 5

	fmt.Println("🎯 Guess the number (1 to 20)")
	fmt.Println("You have 5 attempts")

	for i := 1; i <= attempts; i++ {
		var guess int
		fmt.Printf("Attempt %d: Enter your guess: ", i)
		fmt.Scan(&guess)

		if guess == secret {
			fmt.Println("🎉 Correct! You won!")
			return
		} else if guess < secret {
			fmt.Println("⬆️ Too low!")
		} else {
			fmt.Println("⬇️ Too high!")
		}
	}

	fmt.Printf("❌ Game Over! The correct number was %d\n", secret)
}
