package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	// 0G Chain RPC endpoint
	evmRpcURL = "https://evmrpc-testnet.0g.ai/"
	// 请将此处替换为您的 Indexer URL
	indexerURL = "https://indexer-storage-testnet-turbo.0g.ai"
	// 请将此处替换为您的私钥
	privateKey = "0x6662dda12f19ffac11724722f1aa4764fd79add5ed361dd8d553c55a91884e30"
	// 0g-storage-client.exe 的路径
	clientExecutable = "d:\\0G_project\\0g-storage-client\\0g-storage-client.exe"
	// 分割文件所在的目录
	partsDirectory = "d:\\0G_project"
)

func main() {
	if indexerURL == "YOUR_INDEXER_URL" || privateKey == "YOUR_PRIVATE_KEY" {
		fmt.Println("错误：请在代码中设置 indexerURL 和 privateKey 常量。")
		os.Exit(1)
	}

	files, err := filepath.Glob(filepath.Join(partsDirectory, "largefile.bin.part*"))
	if err != nil {
		fmt.Printf("查找文件分片时出错: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Println("未找到文件分片。请先运行 split_large_file.go。")
		os.Exit(1)
	}

	fmt.Printf("找到了 %d 个文件分片，准备上传...\n", len(files))

	for _, file := range files {
		fmt.Printf("\n--- 正在上传文件: %s ---\n", filepath.Base(file))

		// 构建上传命令
		cmd := exec.Command(clientExecutable,
			"upload",
			"--url", evmRpcURL,
			"--file", file,
			"--indexer", indexerURL,
			"--key", privateKey,
			"--fragment-size", "419430400", // 400MB
		)

		fmt.Printf("执行命令: %s\n", strings.Join(cmd.Args, " "))

		// 执行命令并获取输出
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("上传文件 %s 时出错: %v\n", filepath.Base(file), err)
			fmt.Printf("错误输出: %s\n", string(output))
		} else {
			fmt.Printf("成功上传文件 %s。\n", filepath.Base(file))
			fmt.Printf("输出: %s\n", string(output))
		}
		
	}

	fmt.Println("\n--- 所有文件上传完成 ---")
}