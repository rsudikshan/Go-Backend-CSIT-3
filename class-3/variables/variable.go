package variables

import "fmt"

const (
	DOGGY = "RAMBO"
	AGE = 1
)

var cat = "MEOW"
var dog string = "WOOF"
const crow = "kakk"
const eagle string = "CHI"
var undeclared string

func Demo() {
	undeclared = "now declared"
	rat := "jerry"
	fmt.Print(cat)
	fmt.Print(dog)
	fmt.Print(rat)
}