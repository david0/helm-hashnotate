package main

import (
	"fmt"
	"os"

	"github.com/ottodavid/helm-hashnotate/pkg"
)

func main() {
	if err := pkg.Process(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "helm-hashnotate: %v\n", err)
		os.Exit(1)
	}
}
