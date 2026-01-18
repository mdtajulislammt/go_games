package game

import "math/rand"

func generateSecret(max int) int {
	return rand.Intn(max) + 1
}

func getHint(secret, guess int) string {
	if guess < secret {
		return "⬆️ Too low!"
	}
	return "⬇️ Too high!"
}
