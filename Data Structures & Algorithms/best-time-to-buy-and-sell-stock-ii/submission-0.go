func maxProfit(prices []int) int {
  profit := 0;
  cp := prices[0];
  sp := prices[0];
  for _, p := range(prices){
	if p < sp {
		profit += sp - cp;
		cp = p;
		sp = p;  
	}else{
		sp = p;
	}
  }
  return profit + sp - cp;
}
