package main

import (
	"fmt"
)

func Unique(slice []int) []int{
	var res []int
	res = append(res, slice[0])

	for i := 1; i < len(slice); i++ {
		counter := 0
		for j := 0; j < len(res); j++ {
			if slice[i] == res[j] {
				counter++
				break
			} 
		}
		if counter == 0 {
			res = append(res, slice[i])
		}
	}

	return res
}

func Intersection(slice_one []int, slice_two []int) []int{
	var res []int
	for i := 0; i < len(slice_one); i++{
		for j := 0; j < len(slice_two); j++ {
			if slice_one[i] == slice_two[j] {
				res = append(res, slice_one[i])
			}
		}
	}

	return res
}

func UniqueOfTwo(slice_one []int, slice_two []int) []int{
	var res []int

	res = append(slice_one, slice_two...)

	return Unique(res)
}


func main() {

	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}

	fmt.Print(Unique(a),", ", Unique(b), "\n")
	fmt.Println(Intersection(Unique(a), Unique(b)))
	fmt.Println(UniqueOfTwo(a, b))

}	



