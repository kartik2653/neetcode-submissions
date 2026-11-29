func longestConsecutive(nums []int) int {
 if len(nums) == 0 {
	return 0;
 }
 set := make(map[int]int);
 for _, v := range(nums){
  set[v] = -1;
 }

 seqStartInt := make(map[int]int);
 for _, v := range(nums){
	_, isPresent := set[v-1];
	if !isPresent{
     seqStartInt[v] = -1;
	}
 }
 maxSize := 1;
 for v, _ := range(seqStartInt){
	end := v + 1
	 for {
		if _, isPresent := set[end]; isPresent{
			maxSize = max(maxSize, end - v + 1);
			end++;
		}else{
			break;
		}
	}

 }

 return maxSize;

}
