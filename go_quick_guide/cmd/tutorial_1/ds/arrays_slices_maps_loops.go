package ds

import "fmt"

func Arrays() {
	var intArr [3]int32
	intArr[1] = 12
	fmt.Println(intArr[0])   // 0
	fmt.Println(intArr[1:3]) // [12, 0]

	fmt.Println(&intArr[0])
	fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])
	intArr2 := [...]int32{1, 2, 3}
	// var intArr2 [3]int32 = [3]int32{1, 2, 3}
	// or intArr2 := [3]int32{1, 2, 3}
	fmt.Println(intArr2)

	var intSlices []int32 = []int32{4, 5, 6}
	fmt.Printf("The length: %v and caps: %v\n", len(intSlices), cap(intSlices))
	intSlices = append(intSlices, 7)
	fmt.Printf("The length: %v and caps: %v\n", len(intSlices), cap(intSlices))

	var intSlices2 []int32 = []int32{8, 9}
	intSlices = append(intSlices, intSlices2...)
	fmt.Println(intSlices)

	// var intSlice3 []int32 = make(int32[], 3, 8 )// /* length *//* capacity */

}
