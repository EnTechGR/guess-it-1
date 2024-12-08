package main

import (
	"fmt"
	"os"
	"sort"
)

func main() {
	// Initialize a variable for input and a slice to hold the dataset
	var num int
	arr := []int{}

	// Read up to 12500 numbers from standard input
	for i := 0; i < 12500; i++ {
		fmt.Fscan(os.Stdin, &num) // Read an integer from standard input
		arr = append(arr, num)   // Add it to the dataset

		// Calculate and print the range (lower and upper bounds)
		low, up := Range(arr)
		fmt.Println(low, up)
	}
}

// Median calculates the median of the dataset, excluding outliers
func Median(arr []int) int {
	if len(arr) == 0 {
		return 0 // Return 0 if the dataset is empty
	}

	// Remove outliers from the dataset
	filteredArr := filterOutliers(arr)

	// Fallback to the last value if all numbers are filtered out
	if len(filteredArr) == 0 {
		return arr[len(arr)-1]
	}

	// Sort the filtered dataset to find the median
	sort.Ints(filteredArr)
	n := len(filteredArr)

	// Compute and return the median
	if n%2 == 1 {
		return filteredArr[(n-1)/2] // Odd case: middle element
	} else {
		return (filteredArr[n/2] + filteredArr[n/2-1]) / 2 // Even case: average of two middle elements
	}
}

// filterOutliers filters out extreme values from the dataset using the IQR method
func filterOutliers(arr []int) []int {
	// If the dataset is small, skip outlier filtering
	if len(arr) <= 5 {
		return arr
	}

	// Create a sorted copy of the dataset
	sorted := make([]int, len(arr))
	copy(sorted, arr)
	sort.Ints(sorted)

	// Calculate Q1 (25th percentile), Q3 (75th percentile), and the IQR
	q1Index := len(sorted) / 4
	q3Index := 3 * len(sorted) / 4
	q1 := sorted[q1Index]
	q3 := sorted[q3Index]
	iqr := q3 - q1

	// Define bounds for non-outlier values
	lowerBound := q1 - int(1.5*float64(iqr))
	upperBound := q3 + int(1.5*float64(iqr))

	// Filter the dataset to exclude values outside the bounds
	var filtered []int
	for _, num := range arr {
		if num >= lowerBound && num <= upperBound {
			filtered = append(filtered, num)
		}
	}

	return filtered
}

// Range calculates the lower and upper bounds around the median
func Range(arr []int) (int, int) {
	// Calculate the median of the dataset
	median := Median(arr)

	// Define the range bounds
	low := max(1, median-45) // Ensure the lower bound is at least 1
	up := median + 45        // Upper bound is median + 45

	return low, up
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
