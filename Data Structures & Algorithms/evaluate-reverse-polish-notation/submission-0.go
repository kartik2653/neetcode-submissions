func evalRPN(tokens []string) int {
n := len(tokens);
result := make([]int,n,n);
size := 0;
for _, token := range(tokens){
	if token == "+"{
      addn := result[size - 1] + result[size - 2];
	  result[size - 2] = addn;
	  size--;
	}else if token == "-"{
      subn := result[size - 2] - result[size - 1];
	  result[size - 2] = subn;
	  size--;
	}else if token == "*"{
      subn := result[size - 1] * result[size - 2];
	  result[size - 2] = subn;
	  size--;
	}else if token == "/"{
      subn := result[size - 2] / result[size - 1];
	  result[size - 2] = subn;
	  size--;
	}else{
		result[size], _ = strconv.Atoi(token);
		size++;
	}

}
return result[0];
}
