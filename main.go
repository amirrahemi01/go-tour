package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

func add(x, y int) int { // instead of x int, y int u can use like x, y int.
	return x + y
}

func swap(x, y string) (string, string) {
	return y, x
}

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // naked reuturn
}

var i, j int = 1, 2 


	// Const: consts can be variables, string or number. also cannot be used like :=
	const (
		Big = 1 << 100
		Small = Big >> 99
	)

	func needInt(x int) int {
		return x*10 + 1
	}

	func needFloat(x float64) float64 {
		return x * 0.1
	}

func main() {
	fmt.Println("Hello Bitch world", "DM")
	fmt.Println("TIME IS NOW", time.Now())

	fmt.Println("My Favortie Number Is", rand.Intn(10) + 1) // when we use + 1. the 0 don't list and range is 1 to 10
	// but when we use like (10) the range is 0 to 9

	fmt.Printf("Now u have %g problems.\n", math.Sqrt(10))

	fmt.Println(math.Pi) // In GO the name starts with capital letter
	fmt.Println("40 + 30 is:", add(40, 30))

	a, b := swap("hello", "world")
	fmt.Println(a, b)

	fmt.Println(split(17))

	var c, python, js = true, false, "no!"
	fmt.Println(i, j, c, python, js)

	var m, n int = 1, 2
	k := 3
	l, o, p := true, false, "NO!"
	fmt.Println(m, n, k, l, o, p)

	//example with float64
	price := 59.99
	taxRate := 0.09 // 9%
	discount := 5.50 // $5.50 off coupon

	taxAmount := price * taxRate
	finalTotal := price + taxAmount - discount

	fmt.Printf("Orginal Price: $%v\n", price)
	fmt.Printf("Tax Amount (9%%): $%.2f\n", taxAmount)
	fmt.Printf("Final Total Cost: $%.2f\n", finalTotal)

	var xx, yy = 3, 4

	// Explicitly converts 25 (int) to 25.0 (float64) for the Sqrt function
	var ff float64 = math.Sqrt(float64(xx*xx + yy*yy))
	var zz uint = uint(ff)
	fmt.Println(xx, yy, zz)

	// MIDNIGHT JUNE 9 ;k
	whatIsThat := 42.2
	fmt.Printf("Type of whatIsThat is %T\n", whatIsThat) 

    fmt.Println(needInt(Small))
	fmt.Println(needFloat(Small))
	fmt.Println(needFloat(Big))
}