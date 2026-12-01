import (
	"slices"
)
func majorityElement(nums []int) []int {
 slices.Sort(nums);
 n := len(nums);

 result := make([]int,0,n);
 lastIndex := -1;
 for i := 0 ;i < n; i++{
	j := i + (n/3);
	if j < n {
		if nums[j] == nums[i]{
			if lastIndex == -1{
				result = append(result, nums[i]);
			}else{
				if nums[i] != nums[lastIndex]{
				result = append(result, nums[i]);	
				}
			}
			lastIndex = i;
		}
	}
 }

 return result;

}
