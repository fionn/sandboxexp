package main

import (
	_ "embed"
	"fmt"

	"github.com/fionn/sandboxexp/darwin/subprocess"
)

//go:embed profile.sb
var profile string

func main() {
	if !sandboxSubprocess.IsSandboxed() {
		err := sandboxSubprocess.Exec(profile)
		if err != nil {
			fmt.Println(err)
			panic(err)
		}
		return
	}

	fmt.Println("should be sandboxed")
}
