package games

import "fmt"

func Removeduplicates(nums []int) []int {
	var result []int
	for _, n := range nums {
		found := false
		for _, r := range result {
			if r == n {
				found = true
				break
			}
		}
		if !found {
			result = append(result, n)
		}
	}
	return result
}
func Slicemaster() {

	nums := []int{1, 2, 2, 3, 4, 4, 5, 7}
	fmt.Println("Original:", nums)
	fmt.Println("Unique:", Removeduplicates(nums))

}
