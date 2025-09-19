package main

import (
	"github.com/denisbrodbeck/machineid"
)

func main() {
	id, err := machineid.ID()
	if err != nil {
		panic(err)
	}
	println(id)
}
