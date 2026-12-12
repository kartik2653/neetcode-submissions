type MinStack struct {
 stack []int;
 minTillInd []int;
 size int;
}

func Constructor() MinStack {
 return MinStack{
	stack : make([]int,30000,30000),
	minTillInd : make([]int,30000,30000),
	size : 0,
 }
}

func (this *MinStack) Push(val int) {
 this.stack[this.size] = val;
 if this.size == 0{
	this.minTillInd[this.size] = val
 }else{
	this.minTillInd[this.size] = min(this.minTillInd[this.size-1], val);
}
this.size++;
}

func (this *MinStack) Pop() {
 this.size--;
}

func (this *MinStack) Top() int {
return this.stack[this.size - 1];
}

func (this *MinStack) GetMin() int {
return this.minTillInd[this.size - 1]
}
