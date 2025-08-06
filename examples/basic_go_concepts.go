package main

import (
	"fmt"
	"time"
)

// Go vs C# Comparison Examples

// 1. Struct vs Class
// In C#: public class Person { public string Name { get; set; } }
type Person struct {
	Name string
	Age  int
}

// Method on struct (similar to class methods in C#)
func (p Person) Greet() string {
	return fmt.Sprintf("Hello, I'm %s", p.Name)
}

// Pointer receiver method (allows modification)
func (p *Person) HaveBirthday() {
	p.Age++
}

// 2. Interface (implicitly implemented, unlike C#)
type Greeter interface {
	Greet() string
}

// Person automatically implements Greeter interface
// No explicit "implements" keyword needed

// 3. Error handling (explicit vs exceptions in C#)
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// 4. Multiple return values (not common in C#)
func getNameAndAge() (string, int) {
	return "Alice", 30
}

// 5. Slices vs Arrays/Lists
func sliceExamples() {
	// Slice (similar to List<T> in C#)
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("Slice:", numbers)
	
	// Append to slice
	numbers = append(numbers, 6, 7)
	fmt.Println("After append:", numbers)
	
	// Slice operations
	subset := numbers[1:4] // Similar to LINQ Take/Skip
	fmt.Println("Subset [1:4]:", subset)
}

// 6. Maps (similar to Dictionary<K,V> in C#)
func mapExamples() {
	// Create map
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
	}
	
	// Access value
	aliceAge := ages["Alice"]
	fmt.Printf("Alice is %d years old\n", aliceAge)
	
	// Check if key exists (unlike C# where you'd use TryGetValue)
	if age, exists := ages["Charlie"]; exists {
		fmt.Printf("Charlie is %d years old\n", age)
	} else {
		fmt.Println("Charlie not found")
	}
}

// 7. Goroutines (async/await equivalent in Go)
func goroutineExamples() {
	// Start a goroutine (similar to Task.Run in C#)
	go func() {
		fmt.Println("Running in goroutine")
	}()
	
	// Channel for communication (no direct C# equivalent)
	messages := make(chan string)
	
	// Send message in goroutine
	go func() {
		messages <- "Hello from goroutine"
	}()
	
	// Receive message
	msg := <-messages
	fmt.Println("Received:", msg)
}

// 8. Defer (similar to using/finally in C#)
func deferExample() {
	defer fmt.Println("This runs at the end of the function")
	defer fmt.Println("This runs second to last")
	
	fmt.Println("This runs first")
	fmt.Println("This runs second")
}

// 9. Pointers (explicit in Go, hidden in C# reference types)
func pointerExamples() {
	x := 42
	p := &x // Get pointer to x
	
	fmt.Printf("Value: %d, Address: %p\n", x, p)
	fmt.Printf("Value via pointer: %d\n", *p)
	
	*p = 100 // Modify value through pointer
	fmt.Printf("New value: %d\n", x)
}

// 10. Function types (similar to delegates/Func<> in C#)
type MathOperation func(int, int) int

func add(a, b int) int {
	return a + b
}

func multiply(a, b int) int {
	return a * b
}

func functionTypeExample() {
	var operation MathOperation
	
	operation = add
	fmt.Printf("Add: %d\n", operation(5, 3))
	
	operation = multiply
	fmt.Printf("Multiply: %d\n", operation(5, 3))
}

func main() {
	fmt.Println("=== Go Concepts for C# Developers ===")
	
	// 1. Struct example
	fmt.Println("\n1. Structs and Methods:")
	person := Person{Name: "John", Age: 25}
	fmt.Println(person.Greet())
	person.HaveBirthday()
	fmt.Printf("After birthday: %+v\n", person)
	
	// 2. Interface example
	fmt.Println("\n2. Interface (implicit implementation):")
	var greeter Greeter = person
	fmt.Println(greeter.Greet())
	
	// 3. Error handling
	fmt.Println("\n3. Error Handling:")
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Result: %.2f\n", result)
	}
	
	// Error case
	_, err = divide(10, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	
	// 4. Multiple return values
	fmt.Println("\n4. Multiple Return Values:")
	name, age := getNameAndAge()
	fmt.Printf("Name: %s, Age: %d\n", name, age)
	
	// 5. Slices
	fmt.Println("\n5. Slices:")
	sliceExamples()
	
	// 6. Maps
	fmt.Println("\n6. Maps:")
	mapExamples()
	
	// 7. Goroutines
	fmt.Println("\n7. Goroutines:")
	goroutineExamples()
	time.Sleep(100 * time.Millisecond) // Wait for goroutine to complete
	
	// 8. Defer
	fmt.Println("\n8. Defer:")
	deferExample()
	
	// 9. Pointers
	fmt.Println("\n9. Pointers:")
	pointerExamples()
	
	// 10. Function types
	fmt.Println("\n10. Function Types:")
	functionTypeExample()
}