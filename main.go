package main

import (
	"fmt"

	"github.com/joho/godotenv"
	//"dbreports/pkg/database"
)

func main() {
	fmt.Println("Main started up")
	fmt.Println("Reading env variables")
	if err := godotenv.Load(); err != nil {
		fmt.Println(".env file not found – continuing, will read variables from the task definition")
	}
}
