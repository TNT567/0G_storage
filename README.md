0G作业
实现整个流程非常顺利：
1. 创建文件 ： create_large_file.go 成功运行
2. 切分文件 ： split_large_file.go 成功将大文件切分成了 largefile.bin.part0 到 largefile.bin.part10 这 11 个分片。
3. 上传文件 ： upload_files.go 成功将所有 11 个文件分片上传到了 0G 存储网络。我们可以看到每个文件上传后都返回了唯一的根哈希。
