package main
import(
	"fmt"
	."golang/user"
)

func main() {
	fmt.Println("Hello, World!")

	name := "Pritam"
	const pi = 3.14
	fmt.Printf("Name: %s, Pi: %.2f\n", name, pi)

	check := true
	fmt.Printf("Check: %t\n", check)

	var num int = 43
	if num%2 == 0 {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}
	var state string = ""
	switch state {
	case "KN":
		fmt.Println("Karnataka")
	case "MH":
		fmt.Println("Maharashtra")
	default:
		fmt.Println("Unknown State")

	}
	
	fmt.Println("User Name:", GetUserName())
	
}
