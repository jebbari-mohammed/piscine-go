package main

import "fmt"

const (
	OPEN  = "open"
	CLOSE = "closed"
)

type Door struct {
	state string
}

func OpenDoor(ptrDoor *Door) {
	ptrDoor.state = OPEN
}

func CloseDoor(ptrDoor *Door) {
	ptrDoor.state = CLOSE
}

func IsDoorOpen(ptrDoor *Door) bool {
	return ptrDoor.state == OPEN
}

func IsDoorClose(ptrDoor *Door) bool {
	return ptrDoor.state == CLOSE
}

func main() {
	door := &Door{}

	OpenDoor(door)

	if IsDoorClose(door) {
		OpenDoor(door)
	}

	if IsDoorOpen(door) {
		CloseDoor(door)
	}

	if door.state == OPEN {
		CloseDoor(door)
	}

	fmt.Println("Final Door State:", door.state)
}
