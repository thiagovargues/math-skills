package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sort"

)

if len(os.Args) < 2 {

	fmt.Println("Usage: go run . <file>")
    return
}


func average (nums []float64) float64 {
	
	var sum float64 = 0.0

	for _, i := range nums {

		sum += i
	}
	avg := sum / float64(len(nums))

	return avg
}

func median (nums []float64) float64 {

	sort.Float64s(nums)

	n:= len(nums)

	if len(nums)%2 == 0 {

		return (nums[n/2-1] + nums[n/2]) / 2

	} else {
		return nums [n/2]
	}
}

func variance (nums []float64) float64 {

	if len(nums) == 0 {
		return 0
	}
	mean := average(nums)

	var sumSquareDiffs float64 = 0 // Sum of squared differences

	for _, i:= range nums {

		diff := i - mean
		
		sumSquareDiffs += diff * diff
	}
	
	
	
	variance := sumSquareDiffs / float64(len(nums))

	return variance
}
func stdDev(nums []float64) float64 {
 
    v := variance(nums)

	sr := math.Sqrt(v) // sr = square root de v
	
	return sr
}

func roundToInt(x float64) int {

    return int(math.Round(x))
}