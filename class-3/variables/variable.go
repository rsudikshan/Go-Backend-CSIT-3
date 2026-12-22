package variables
 
import "fmt"
 
// Package-level variables must start with var, := is not allowed here.
 
// Dog is exported because it starts with a capital letter.
var Dog string = "Doggy" // explicit type (optional here, as it can be inferred)
 
// Rat is exported. Its type (string) is inferred from the value.
var Rat = "Rat"
 
var rabbit = "Rabbit" // unexported
 
// Related variables can be grouped in one block.
var (
	lion  = "Lion"
	tiger = "Tiger"
)
 
// Cat is an exported, untyped constant. A constant cannot be reassigned.
const Cat = "Cat"
 
const maxPets int = 5 // unexported, typed constant
 
// iota numbers the constants in a block: 0, 1, 2, ...
const (
	sunday  = iota // 0
	monday         // 1
	tuesday        // 2
)
 
// Demo prints examples of each kind of declaration.
func Demo() {
	// 1. var with a type and no value: gets the "zero value"
	var name string // ""
	var age int     // 0
	var alive bool  // false
 
	// 2. var with a type and a value
	var weight float32 = 4.5 // without float32 it would be float64
 
	// 3. var with an inferred type
	var color = "Brown"
 
	// 4. Several variables of the same type
	var x, y, z int
 
	// 5. Several variables of different types
	var legs, sound = 4, "Woof"
 
	// 6. Short declaration (only inside functions, the most common form)
	crow := "Crow"
 
	// 7. Short declaration of several variables
	parrot, count := "Parrot", 2
 
	// := needs at least one new name on the left.
	// Here sparrow is new, while crow is only reassigned.
	crow, sparrow := "Raven", "Sparrow"
 
	// = assigns to an existing variable; := declares a new one.
	name = "Bruno"
 
	// Every local variable must be used, or the code will not compile.
	fmt.Printf("%q %d %t\n", name, age, alive)
	fmt.Println(weight, color, x, y, z, legs, sound)
	fmt.Println(crow, parrot, count, sparrow)
	fmt.Println(Dog, Rat, rabbit, lion, tiger)
	fmt.Println(Cat, maxPets, sunday, monday, tuesday)
}