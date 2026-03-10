package main

import "fmt"

func main() {
	var a, b float64
	var c string

	fmt.Println("=== Calculator ===")
	fmt.Print("Enter first number: ")
	fmt.Scanln(&a)

	fmt.Print("Enter second number: ")
	fmt.Scanln(&b)

	fmt.Print("Choose operation (+, -, *, /): ")
	fmt.Scanln(&c)

	fmt.Print("Result: ")
	switch c {
	case "+":
		fmt.Printf("%.2f\n", a+b)
	case "-":
		fmt.Printf("%.2f\n", a-b)
	case "*":
		fmt.Printf("%.2f\n", a*b)
	case "/":
		if b != 0 {
			fmt.Printf("%.2f\n", a/b)
		} else {
			fmt.Println("Error: division by zero!")
		}
	default:
		fmt.Println("Unknown operation. Please use +, -, *, /")
	}
}
