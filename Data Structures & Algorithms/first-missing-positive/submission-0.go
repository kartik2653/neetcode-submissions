func firstMissingPositive(nums []int) int {
 numsSet := make(map[int]int);
 for _, num := range(nums){
	numsSet[num] = -1
 };

 for i := 1 ; i <= len(nums) ; i++{
	if _ , isPresent := numsSet[i]; !isPresent{
		return i;
	}
 };
 return len(nums) + 1;
}
