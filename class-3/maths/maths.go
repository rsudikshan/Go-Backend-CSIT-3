package maths

func Add(a,b int) int {
	return a+b
}

func Sub(a, b int) int {
	return a-b
}

func Divide(a,b int) int {
	return a/b
}

func Mul(a,b int) int {
	return a*b
}

// Unique to Go only
// Multiple returns
func AddAndSub(a, b int)(int,int){
	return a+b, a-b
}

func MulAndDiv(a, b int)(int, int){
	return a*b, a/b
}