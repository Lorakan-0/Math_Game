package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("Игра почнется через...")

	for i := 5; i > 0; i-- {
		fmt.Println(i)
		time.Sleep(1 * time.Second)
	}

	fmt.Println("Поїхали!\n")

	score := 0
	rounds := 5

	fmt.Println("Математична гра!")
	fmt.Println("Виріши приклади:")

	for i := 1; i <= rounds; i++ {
		a := rand.Intn(100)
		b := rand.Intn(100)

		var answer int

		fmt.Printf("Питання %d: %d + %d = ", i, a, b)
		fmt.Scanln(&answer)

		if answer == a+b {
			fmt.Println("Правильно!")
			score++
		} else {
			fmt.Println("Неправильно! Відповідь:", a+b)
		}
	}

	fmt.Println("\nГра скінчена!")
	fmt.Printf("Твій рахунок: %d із %d\n", score, rounds)
}
