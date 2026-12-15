package main

import (
	"fmt"
	"io/ioutil"

	"github.com/jordanbrauer/jade"
	"github.com/jordanbrauer/jade/example/v1.0/internal/pretty"
)

func main() {
	dat, err := ioutil.ReadFile("template.jade")
	if err != nil {
		fmt.Printf("ReadFile error: %v", err)
		return
	}

	tmpl, err := jade.Parse("name_of_tpl", dat)
	if err != nil {
		fmt.Printf("Parse error: %v", err)
		return
	}

	fmt.Printf("\nOutput:\n\n%s", pretty.PrPrint(tmpl))
}
