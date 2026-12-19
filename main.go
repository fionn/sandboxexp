package main

import (
	_ "embed"
	"fmt"
	"os"

	sandboxCgo "github.com/fionn/sandboxexp/darwin/cgo"
)

//go:embed profile.scm
var profile string

func main() {
	err := sandboxCgo.SandboxInit(profile, 0)
	if err != nil {
		panic(err)
	}

	_, err = os.Open("profile.scm")
	if err == nil {
		panic("expected to be denied to read the file")
	}
	fmt.Printf("Successfully prevented file read with error: %s\n", err)
}
