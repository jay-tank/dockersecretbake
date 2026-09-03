package main

import (
	"fmt"
	"os"
)

func main() {
	host := os.Getenv("DATABASE_HOST")
	level := os.Getenv("LOG_LEVEL")
	region := os.Getenv("AWS_REGION")
	fmt.Println(host, level, region)
}
