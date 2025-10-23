package main

import "fmt"

func main() {
	var x int
	var flag bool

	for flag == false {
		fmt.Print("Input number: ")
		fmt.Scanf("%d", &x)
		if x >= 12307 {
			fmt.Println("Invalid input. Number mast be less than 12307")
		} else {
			flag = true
		}
	}

	for x < 12307 {
		if x < 0 {
			x *= -1
		} else if x%7 == 0 {
			x *= 39
		} else if x%9 == 0 {
			x = x*13 + 1
			continue
		} else {
			x = (x + 2) * 3
		}
		if x%9 == 0 && x%13 == 0 {
			fmt.Println("service error")
			flag = false
			break
		} else {
			x += 1
		}
	}
	if flag {
		fmt.Printf("Result: %d", x)
	}
}
