# 0G Storage Example

A Go command-line application for interacting with [0G](https://0g.ai/) decentralized storage network, providing file upload and download functionality.

## Features

- **File Upload**: Split files and upload to 0G decentralized storage network
- **File Download**: Download and reassemble files from 0G network using root hashes
- **Distributed Storage**: Support distributed storage of files across multiple storage nodes
- **Web3 Integration**: Integration with blockchain network to ensure decentralized data storage

## Environment Configuration

Create a `.env` file in the project root directory and configure the following environment variables:

```bash
# Blockchain RPC node
EVM_RPC=your_ethereum_rpc_endpoint

# Private key (for blockchain interactions)
PRIVATE_KEY=your_private_key

# 0G Indexer RPC node
INDEXER_RPC=your_0g_indexer_rpc_endpoint

# File path to upload (required for upload command)
FILE_NAME=path/to/your/file

# File fragment size in bytes (required for upload command)
FRAGMENT_SIZE=1048576

# File root hashes list (required for download command, comma-separated)
ROOTS=root_hash1,root_hash2,root_hash3
```

## Build and Run

### Build the program

```bash
go build .
```

### Upload file

```bash
./0g-storage-example upload
```

After upload completes, the program will output the list of root hashes. Save these hashes for later download.

### Download file

```bash
./0g-storage-example download
```

The downloaded file will be saved as `downloaded_file.bin`.

## Workflow

### Upload Process

1. **Connect to Blockchain**: Use Web3 client to connect to Ethereum network
2. **Query Storage Nodes**: Get available 0G storage nodes through indexer
3. **File Fragmentation**: Split file into fragments of specified size
4. **Distributed Upload**: Upload file fragments to multiple storage nodes
5. **Generate Root Hashes**: Generate root hashes for each file fragment for location

### Download Process

1. **Connect to Blockchain**: Establish connection to blockchain network
2. **Query Fragment Locations**: Query storage locations of file fragments through indexer
3. **Download Fragments**: Download file fragments from various storage nodes
4. **File Reassembly**: Reassemble downloaded fragments into complete original file

## Project Structure

```
├── main.go              # Program entry point, loads environment variables
├── cmd/
│   ├── root.go          # Root command definition
│   ├── upload.go        # Upload command implementation
│   └── download.go      # Download command implementation
├── go.mod               # Go module dependencies
└── README.zh.md         # Chinese documentation
```

## Dependencies

- `github.com/0gfoundation/0g-storage-client` - 0G storage client library
- `github.com/spf13/cobra` - Command-line framework
- `github.com/joho/godotenv` - Environment variable management

## Notes

1. **Private Key Security**: Please keep your private key secure and do not commit it to the code repository
2. **Network Connection**: Ensure access to configured RPC nodes and storage nodes
3. **Fragment Size**: Set fragment size appropriately to balance upload speed and storage efficiency
4. **Node Availability**: Hardcoded storage node addresses may need adjustment based on actual situations

## License

This project follows open source license, please refer to the LICENSE file in the project root directory.
