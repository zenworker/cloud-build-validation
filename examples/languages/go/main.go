package main

import (
	"fmt"

	"github.com/google/uuid"
)

func main() {
	id := uuid.NewSHA1(uuid.NameSpaceDNS, []byte("cloud-build-validation"))
	fmt.Println("cloud-build go static validation")
	fmt.Println("deterministic-uuid=" + id.String())
}
