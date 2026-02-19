package main

import (
	"errors"
	"fmt"
	"go_quick_guide/cmd/tutorial_1/ds"
	"unicode/utf8"
)

func main() {
	fmt.Println("Hello buddy")
	var intNum int
	var intNum16 int16 = 32767
	intNum16 = intNum16 + 1
	fmt.Println("Hello buddy", intNum, intNum16)

	var fNum float32 = 4.3
	fmt.Println("hey man printing float", fNum)

	var mystring string = "hello world"
	fmt.Println("my string and its length", mystring, len(mystring))

	fmt.Println("my string length if it has some special character", utf8.RuneCountInString(mystring))
	var myRune rune = 'a'
	fmt.Println(myRune)

	var mybool bool = false
	fmt.Println(!mybool)

	name, age, sex, dob := "Avneesh Gupta", 30, "Male", "xxxx"
	fmt.Println(name, age, sex, dob)

	const myConst string = "hey man"
	fmt.Println(myConst)

	functions()
	switchCases()
	ds.Arrays()
}

func switchCases() {
	var d, r, err = divRemWithError(23, 0)
	switch {
	case err != nil:
		fmt.Println("Error occured")
	case r == 0:
		fmt.Println("Other case")
	default:
		fmt.Printf("The result %v, %v", d, r)
	}
	// No need of break in each catch

	switch r {
	case 0:
		fmt.Printf("zero man")
	case 1, 2:
		fmt.Printf("The division was close")
	default:
		fmt.Println("Not closed buddy")
	}
}

func functions() {
	base := 2.0
	power := 10

	fmt.Println(base, power, baseToThePower(base, power))

	// Return two value

	var div, rem = divRem(20, 7)
	fmt.Printf("The result of integer division is %v with reminder %v\n", div, rem)

	var d, r, err = divRemWithError(23, 0)
	if err != nil {
		fmt.Printf("Error message %v", err.Error())
	} else {
		fmt.Printf("values %v %v", d, r)
	}
}
func baseToThePower(base float64, power int) float64 {
	result := 1.0
	for power > 0 {
		if power&1 == 1 {
			result = result * base
		}
		base = base * base
		power >>= 1
	}
	return result
}

func divRem(x int, y int) (float32, int) {
	return float32(x) / float32(y), x % y
}

func divRemWithError(x int, y int) (float32, int, error) {
	var err error
	if y == 0 {
		err = errors.New("X can't be 0")
		return 0, 0, err
	}
	return float32(x) / float32(y), x % y, err
}
