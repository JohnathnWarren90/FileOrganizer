package main

import (
	"FileOrganizer/src"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Missing Arguments!")
		return
	}

	command := os.Args[1]

	switch command {
	case "scan":
		if len(os.Args) < 3 {
			fmt.Println("Missing Path")
			return
		}

		path := os.Args[2]

		fmt.Println(" Scanning:", path)

		err := src.Scanning(path)
		if err != nil {
			fmt.Println(err)
			return
		}

	default:
		fmt.Println("Unknown Command")
	}
}
