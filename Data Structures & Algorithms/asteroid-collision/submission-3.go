func asteroidCollision(asteroids []int) []int {
 n := len(asteroids);
 result := make([]int,n,n);
 size := 0;
 for _ , asteroid := range(asteroids){
	fmt.Println(size);
  if size == 0 {
	result[size] = asteroid;
	//result[0] = -2
	//size = 1
	size++;
  }else{
	c := canCollide(result[size - 1], asteroid);
	fmt.Println(c);
	if !c {
		result[size] = asteroid;
		size++;
		continue;
	}
	asteroidD := true;
	for size > 0 && canCollide(result[size - 1], asteroid) {
		top := result[size - 1];

		if sizeOf(top) > sizeOf(asteroid){
			asteroidD = true;
			break;
		}else if sizeOf(asteroid) > sizeOf(top){
			asteroidD = false;
			size--;
		}else{
			asteroidD = true;
			size--;
			break;
		}
	}
	if !asteroidD{
		result[size] = asteroid;
		size++;
	} 
  }
 }
 return result[0:size];
}


func sizeOf(a int) int {
	if a < 0 {
		return a * -1;
	}
	return a;
}

func canCollide(a,b int) bool{
	if a > 0 && b < 0{
		return true
	}
	return false;
}
