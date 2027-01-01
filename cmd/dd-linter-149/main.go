package main

import (
	"fmt"
	"os"

	"github.com/kolwqaj9-cpu/dd-linter-149"
)

func main() {
	src := ""
	if len(os.Args) > 1 {
		src = os.Args[1]
	}
	fmt.Println(ddlinter.GateURL(src))
}
