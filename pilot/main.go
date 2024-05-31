package main

import "fmt"

type Aircraft int

const (
	AIRCRAFT1 Aircraft = iota + 1
)

type Pilot struct {
	Name     string
	Life     float64
	Age      int
	Aircraft Aircraft
}

func main() {
	var donnie Pilot
	donnie.Name = "Donnie"
	donnie.Life = 100.0
	donnie.Age = 24
	donnie.Aircraft = AIRCRAFT1

	fmt.Println(donnie)
}
