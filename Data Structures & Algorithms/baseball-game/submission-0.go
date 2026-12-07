func calPoints(operations []string) int {
 n := len(operations);
 record := make([]int,n);
 recordInd := 0;
 for _, v := range(operations){
	if v == "+"{
     record[recordInd] = record[recordInd - 1] + record[recordInd - 2];
	 recordInd++;
	}else if (v == "C"){
     recordInd--;
	}else if(v == "D"){
		record[recordInd] = 2 * record[recordInd - 1];
		recordInd++;
	}else{
		record[recordInd],_ = strconv.Atoi(v);
		recordInd++;
	}
 }

 sum := 0;
 for i := 0 ; i < recordInd ; i++{
	sum += record[i];
 }
 return sum;

}
