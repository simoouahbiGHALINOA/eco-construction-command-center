package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-construction-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "progress-entry", Priority: 5},
		{ID: "secondary", Action: "progress-entry", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Construction operations: %v\n", result.Accepted)
}
