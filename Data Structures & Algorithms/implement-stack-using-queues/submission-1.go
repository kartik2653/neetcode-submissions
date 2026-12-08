type MyStack struct {
 start int;
 end int;
 queue []int;
}

func Constructor() MyStack {
 stack := MyStack{
	start : 0,
	end : 0,
	queue : make([]int,100,100),
 }
 return stack;
}

func (this *MyStack) Push(x int) {
 this.queue[this.end] = x;
 this.end++;
}

func (this *MyStack) Pop() int {
 copyQueue := make([]int, this.end - this.start - 1);
 i := 0;
 for i < this.end - 1{
	copyQueue[i] = this.queue[i];
	i++;
 }
 lastElement := this.queue[i];
 this.start = 0;
 this.end = 0;
 for _, v := range(copyQueue){
	this.Push(v);
 }
 return lastElement;
}

func (this *MyStack) Top() int {
copyQueue := make([]int, this.end - this.start - 1);
 i := 0;
 for i < this.end - 1{
	copyQueue[i] = this.queue[i];
	i++;
 }
 lastElement := this.queue[i];
 this.start = 0;
 this.end = 0;
 for _, v := range(copyQueue){
	this.Push(v);
 }
 this.Push(lastElement);
 return lastElement;
}

func (this *MyStack) Empty() bool {
 return this.end  == 0;
}


/**
 * Your MyStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Top();
 * param4 := obj.Empty();
 */
