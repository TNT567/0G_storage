package main

import (
	"fmt"
	"os"
)

func main() {
	const fileSize = 4 * 1024 * 1024 * 1024 // 4GB
	fileName := "largefile.bin"

	fmt.Printf("Creating a %d GB file named %s...\n", fileSize/(1024*1024*1024), fileName)

	file, err := os.Create(fileName)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close()

	if err := file.Truncate(fileSize); err != nil {
		fmt.Printf("Error truncating file: %v\n", err)
		return
	}

	fmt.Println("File created successfully!")
}