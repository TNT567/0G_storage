package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	const chunkSize = 400 * 1024 * 1024 // 400MB
	inputFile := "largefile.bin"

	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	buffer := make([]byte, chunkSize)

	for i := 0; ; i++ {
		n, err := file.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Printf("Error reading file: %v\n", err)
			return
		}

		outputFile := fmt.Sprintf("%s.part%d", inputFile, i)
		out, err := os.Create(outputFile)
		if err != nil {
			fmt.Printf("Error creating chunk file: %v\n", err)
			return
		}

		_, err = out.Write(buffer[:n])
		if err != nil {
			fmt.Printf("Error writing to chunk file: %v\n", err)
			out.Close()
			return
		}
		out.Close()

		fmt.Printf("Created chunk: %s\n", outputFile)
	}

	fmt.Println("File splitting completed successfully!")
}