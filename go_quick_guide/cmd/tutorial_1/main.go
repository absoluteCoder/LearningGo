package main

import (
	"fmt"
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
}
