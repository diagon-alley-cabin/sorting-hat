package main

import (
	"github.com/diagon-alley-cabin/sorting-hat/api/rest/bootstrap"
	"go.uber.org/fx"
)

// Sorting Hat — username/password authentication for Diagon Alley Cabin apps.
func main() {
	fx.New(bootstrap.All()).Run()
}
