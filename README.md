# Go Solana Vanity Address Generator

## 1. Install Go 1.21

### Ubuntu/Debian

```bash
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### MacOS

```bash
brew install go sqlite3
```

## 2. Compile the program

```bash
go mod init vanity-generator
go get github.com/mattn/go-sqlite3
go get github.com/mr-tron/base58
```

## 3. Run the generator

```bash
go build -o vanity_generator vanity_generator.go
./vanity_generator
```

The program will create a vanity_keys.db SQLite database file in the current directory.

## Notes

Default threads: 8


