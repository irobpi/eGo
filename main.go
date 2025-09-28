package main

import "fmt"

func processValues(values ...any) {
	// for _, v := range values {
	// 	fmt.Println(v)
	// }
	fmt.Println(values...)
}

func main() {
	numbers := []int{1, 2, 3}

	processValues(numbers...) // comment this line for fix error

	var interfaces []any
	for _, num := range numbers {
		interfaces = append(interfaces, num)
	}

	processValues(interfaces...)
}
