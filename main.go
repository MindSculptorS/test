package main

import "fmt"

func Slices(a, b []int) (unik []int) {
	mapFirst := make(map[int]bool)
	mapSecond := make(map[int]bool)
	for _, i := range a {
		mapFirst[i] = true
	}
	for _, i := range b {
		mapSecond[i] = true
	}
	for i := range mapFirst {
		unik = append(unik, i)
	}
	for i := range mapSecond {
		if !mapFirst[i] {
			unik = append(unik, i)
		}
	}
	return unik
}

func main() {
	// a = [5, 1, 2, 5], b = [4, 2, 5, 1, 1, 2]

	firstArr := []int{5, 1, 2, 5}
	secondArr := []int{4, 2, 5, 1, 1, 2}

	fmt.Print("[")
	for i := 0; i < len(firstArr)-1; i++ {
		if firstArr[i] != firstArr[i+1] {
			fmt.Print(firstArr[i], " ")
		}
	}
	fmt.Print("] ")

	fmt.Print("[")
	for i := 0; i < len(secondArr)-1; i++ {
		if secondArr[i] != secondArr[i+1] {
			fmt.Print(secondArr[i], " ")
		}
	}
	fmt.Println("] ")

	fmt.Print("[")
	for i := 0; i < len(firstArr)-1; i++ {
		k := 0
		for j := 0; j < len(secondArr); j++ {
			if firstArr[i] == secondArr[j] {
				k = firstArr[i]
			}
		}
		fmt.Print(k, " ")
	}
	fmt.Println("] ")

	unik := Slices(firstArr, secondArr)

	fmt.Println(unik)
}
