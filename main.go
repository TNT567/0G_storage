package main

import (
	"fmt"
	"os"
	"os/exec"
)

// runCommand executes a command and prints its output to stdout and stderr.
func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Printf("\n--- Running command: %s ---\n", cmd.String())
	err := cmd.Run()
	if err != nil {
		fmt.Printf("\n--- Error executing command %s: %v ---", cmd.String(), err)
	}
	return err
}

func main() {
	fmt.Println("====== Step 1: Creating 4GB test file... ======")
	if err := runCommand("go", "run", "d:\\0G_project\\create_large_file.go"); err != nil {
		os.Exit(1)
	}
	fmt.Println("\n====== Successfully created test file. ======")

	fmt.Println("\n====== Step 2: Splitting file into chunks... ======")
	if err := runCommand("go", "run", "d:\\0G_project\\split_large_file.go"); err != nil {
		os.Exit(1)
	}
	fmt.Println("\n====== Successfully split file. ======")

	fmt.Println("\n====== Step 3: Uploading file chunks to 0G Storage... ======")
	if err := runCommand("go", "run", "d:\\0G_project\\upload_files.go"); err != nil {
		os.Exit(1)
	}
	fmt.Println("\n====== Successfully uploaded all file chunks. ======")

	fmt.Println("\n\n--- All steps completed! ---")
}