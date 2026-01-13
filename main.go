package main

import (
	"fmt"
	"math/rand/v2"
)

type GameLevel int

const (
	Easy   GameLevel = 1
	Medium GameLevel = 2
	Hard   GameLevel = 3
)

func main() {
	wmessage := `
Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.
You have 5 chances to guess the correct number.
Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)
Enter your choice: `

	fmt.Print(wmessage)

	var sGameLevel GameLevel = Easy

	fmt.Scan(&sGameLevel)

	sGLevelText := ""
	switch sGameLevel {
	case Easy:
		sGLevelText = "Easy"
	case Medium:
		sGLevelText = "Medium"
	case Hard:
		sGLevelText = "Hard"
	}
	wmessage = fmt.Sprintf(`
Great! You have selected the %v difficulty level.
Let's start the game!

`, sGLevelText)

	var rNum = rand.IntN(100) + 1
	var gNum = 0
	var attempts = 0
	maxAttempts := 0
	switch sGameLevel {
	case Easy:
		maxAttempts = 10
	case Medium:
		maxAttempts = 5
	case Hard:
		maxAttempts = 3
	}
	fmt.Print(wmessage)

	for gNum != rNum && attempts < maxAttempts {
		if gNum != 0 {
			if rNum < gNum {
				fmt.Printf("Incorrect! The number is less than %v.\n", gNum)
			} else {
				fmt.Printf("Incorrect! The number is greater than %v.\n", gNum)
			}
		}
		fmt.Print("\nEnter your guess: ")
		fmt.Scan(&gNum)
		attempts++
	}

	if gNum == rNum {
		fmt.Printf("Congratulations! You guessed the correct number in %v attempts.\n", attempts)
	} else {
		if rNum < gNum {
			fmt.Printf("Incorrect! The number is less than %v.\n", gNum)
		} else {
			fmt.Printf("Incorrect! The number is greater than %v.\n", gNum)
		}

		if attempts >= maxAttempts {
			fmt.Print("Maximum tried.\n")
		}
	}
}
