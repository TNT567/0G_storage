package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// 0G Chain RPC endpoint
	evmRpcURL = "https://evmrpc-testnet.0g.ai/"
	// Indexer URL
	indexerURL = "https://indexer-storage-testnet-turbo.0g.ai"
	// 0g-storage-client.exe path
	clientExecutable = "d:\\0G_project\\0g-storage-client\\0g-storage-client.exe"
	// Root hash from the upload
	rootHash = "0x779df4fb5704bce50abcfc177d12f0545b94b70e10cb1d99ec62549172cffdfb8"
	// Directory to save the downloaded file
	downloadDirectory = "d:\\0G_project\\downloaded"
)

func main() {
	// Create download directory if it doesn't exist
	if _, err := os.Stat(downloadDirectory); os.IsNotExist(err) {
		if err := os.MkdirAll(downloadDirectory, 0755); err != nil {
			fmt.Printf("创建下载目录时出错: %v\n", err)
			os.Exit(1)
		}
	}

	outputFile := filepath.Join(downloadDirectory, "downloaded_file.part0")

	fmt.Printf("\n--- 等待 30 秒，以便索引器同步... ---\n")
	time.Sleep(30 * time.Second)

	fmt.Printf("\n--- 正在下载文件，根哈希: %s ---\n", rootHash)

	// Build the download command
	cmd := exec.Command(clientExecutable,
		"download",
		"--indexer", indexerURL,
		"--root", rootHash,
		"--file", outputFile,
	)

	fmt.Printf("执行命令: %s\n", strings.Join(cmd.Args, " "))

	// Execute the command and get the output
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("下载文件时出错: %v\n", err)
		fmt.Printf("错误输出: %s\n", string(output))
		os.Exit(1)
	}

	fmt.Printf("成功下载文件到 %s。\n", outputFile)
	fmt.Printf("输出: %s\n", string(output))

	fmt.Println("\n--- 文件下载完成 ---")
}