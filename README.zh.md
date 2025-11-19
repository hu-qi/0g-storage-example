# 0G 存储示例

这是一个使用 [0G](https://0g.ai/) 分布式存储网络的 Go 命令行应用程序，提供文件上传和下载功能。

## 功能特性

- **文件上传**: 将文件分片后上传到 0G 分布式存储网络
- **文件下载**: 根据根哈希从 0G 网络下载并重组文件
- **分布式存储**: 支持文件在多个存储节点间的分布式存储
- **Web3 集成**: 与区块链网络集成，确保数据的去中心化存储

## 环境配置

在项目根目录创建 `.env` 文件，配置以下环境变量：

```bash
# 区块链 RPC 节点
EVM_RPC=your_ethereum_rpc_endpoint

# 私钥（用于区块链交互）
PRIVATE_KEY=your_private_key

# 0G 索引器 RPC 节点
INDEXER_RPC=your_0g_indexer_rpc_endpoint

# 要上传的文件路径（上传命令需要）
FILE_NAME=path/to/your/file

# 文件分片大小（字节，上传命令需要）
FRAGMENT_SIZE=1048576

# 文件根哈希列表（下载命令需要，逗号分隔）
ROOTS=root_hash1,root_hash2,root_hash3
```

## 构建和运行

### 构建程序

```bash
go build .
```

### 上传文件

```bash
./0g-storage-example upload
```

上传完成后，程序会输出文件的根哈希列表，请保存这些哈希用于后续下载。

### 下载文件

```bash
./0g-storage-example download
```

下载的文件将保存为 `downloaded_file.bin`。

## 工作流程

### 上传流程

1. **连接区块链**: 使用 Web3 客户端连接到以太坊网络
2. **查询存储节点**: 通过索引器获取可用的 0G 存储节点
3. **文件分片**: 将文件分割为指定大小的片段
4. **分布式上传**: 将文件片段上传到多个存储节点
5. **生成根哈希**: 为每个文件片段生成根哈希用于定位

### 下载流程

1. **连接区块链**: 建立与区块链网络的连接
2. **查询片段位置**: 通过索引器查询文件片段的存储位置
3. **下载片段**: 从各个存储节点下载文件片段
4. **文件重组**: 将下载的片段重组为完整的原始文件

## 项目结构

```
├── main.go              # 程序入口，加载环境变量
├── cmd/
│   ├── root.go          # 根命令定义
│   ├── upload.go        # 上传命令实现
│   └── download.go      # 下载命令实现
├── go.mod               # Go 模块依赖
└── README.md            # 英文文档
```

## 依赖库

- `github.com/0gfoundation/0g-storage-client` - 0G 存储客户端库
- `github.com/spf13/cobra` - 命令行框架
- `github.com/joho/godotenv` - 环境变量管理

## 注意事项

1. **私钥安全**: 请妥善保管私钥，不要将其提交到代码仓库
2. **网络连接**: 确保能够访问配置的 RPC 节点和存储节点
3. **分片大小**: 合理设置分片大小以平衡上传速度和存储效率
4. **节点可用性**: 硬编码的存储节点地址可能需要根据实际情况调整

## 许可证

本项目遵循开源许可证，请参考项目根目录的 LICENSE 文件。

## 致谢

- [0G](https://0g.ai/) 提供了分布式存储网络的基础设施
- [0G 存储客户端库](https://github.com/0gfoundation/0g-storage-client) 为 Go 应用程序提供了与 0G 网络的交互功能
- [0G 存储示例](https://github.com/ququzone/0g-storage-example) 展示了如何在 Go 中使用 0G 存储客户端库
