package min

// FindMin finds the minimum value in an array using a divide and conquer approach
func FindMin(values []int) int {
	// Check if array is empty, if so throw an error
	if len(values) == 0 {
		panic("Array must not be empty")
	}
	return findMin(values, 0, len(values)-1)
}

// findMin recursively finds the minimum value in the array
func findMin(arr []int, left, right int) int {
	// Base case: left adn right points are same, means only one index & return it
	if left == right {
		return arr[left]
	}

	// Calculates the middle index
	mid := left + (right-left)/2
	// Recursively calls findMin on the left and right halves
	minLeft := findMin(arr, left, mid)
	minRight := findMin(arr, mid+1, right)

	// Return minLeft if less than minRight, otherwise return minRight
	if minLeft < minRight {
		return minLeft
	}
	return minRight
}
