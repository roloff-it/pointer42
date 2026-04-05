package main

import "fmt"

func failedUpdate(px *int) {
	x2 := 20
	px = &x2
}

func update(px *int) {
	for i := 0; i < 5; i++ {
		*px += 20
		fmt.Println(*px)
	}
}

func main() {
	x := 10
	fmt.Println("Address:", &x)
	failedUpdate(&x)
	fmt.Println("\nBeginn:", x)
	fmt.Println() // prints 10
	update(&x)
	fmt.Println("\nEnd:", x)
}
