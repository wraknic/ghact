package main
// literal inclusion, v4
// never dookie mind, im a dang idiot...
// uh anyways
import (
	"flag"
	"fmt"
)

func main() {
	agePtr := flag.Int("age", 18, "check if old enough")

	flag.Parse()

	if *agePtr >= 18 {
		fmt.Println("You're accepted!")
	} else {
		fmt.Println("You're declined")
	}
}
