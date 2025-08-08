package main

import (
    "crypto/ed25519"
    "crypto/rand"
    "database/sql"
    "fmt"
    "log"
    "sync"
    "sync/atomic"
    "time"
    
    _ "github.com/mattn/go-sqlite3"
    "github.com/mr-tron/base58"
)

const (
    NumThreads = 8
    BatchSize  = 1000
)

var (
    targets        = []string{"pump", "bonk", "bags", "jups", "moon"}
    totalGenerated uint64
    foundCount     uint64
    db             *sql.DB
    dbMutex        sync.Mutex
    startTime      time.Time
)

func checkSuffix(address string) (string, bool) {
    if len(address) < 4 {
        return "", false
    }
    
    suffix := address[len(address)-4:]
    for _, target := range targets {
        if suffix == target {
            return target, true
        }
    }
    return "", false
}

func saveToDb(suffix, publicKey, privateKey string) {
    dbMutex.Lock()
    defer dbMutex.Unlock()
    
    _, err := db.Exec(
        "INSERT INTO keypairs (suffix, public_key, private_key, timestamp) VALUES (?, ?, ?, ?)",
        suffix, publicKey, privateKey, time.Now().Unix(),
    )
    if err != nil {
        log.Printf("Database error: %v", err)
    }
}

func worker(threadID int, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for {
        for i := 0; i < BatchSize; i++ {
            seed := make([]byte, ed25519.SeedSize)
            _, err := rand.Read(seed)
            if err != nil {
                continue
            }
            
            privateKey := ed25519.NewKeyFromSeed(seed)
            publicKey := privateKey.Public().(ed25519.PublicKey)
            
            publicKeyBase58 := base58.Encode(publicKey)
            
            if suffix, found := checkSuffix(publicKeyBase58); found {
                // Solana private key format: seed + public key
                fullPrivateKey := make([]byte, 64)
                copy(fullPrivateKey[:32], seed)
                copy(fullPrivateKey[32:], publicKey)
                privateKeyBase58 := base58.Encode(fullPrivateKey)
                
                fmt.Printf("[Thread %d] Found match! Suffix: %s, Public: %s\n",
                    threadID, suffix, publicKeyBase58)
                
                saveToDb(suffix, publicKeyBase58, privateKeyBase58)
                atomic.AddUint64(&foundCount, 1)
            }
            
            total := atomic.AddUint64(&totalGenerated, 1)
            
            if total%1000000 == 0 {
                elapsed := time.Since(startTime).Seconds()
                rate := float64(total) / elapsed
                found := atomic.LoadUint64(&foundCount)
                
                fmt.Printf("Generated: %d | Found: %d | Rate: %.0f keys/sec\n",
                    total, found, rate)
                
                if total%100000000 == 0 {
                    fmt.Printf("100M milestone: %.2f seconds\n", elapsed)
                }
            }
        }
    }
}

func main() {
    var err error
    db, err = sql.Open("sqlite3", "./vanity_keys.db")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    
    createTable := `
        CREATE TABLE IF NOT EXISTS keypairs (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            suffix TEXT NOT NULL,
            public_key TEXT NOT NULL,
            private_key TEXT NOT NULL,
            timestamp INTEGER NOT NULL
        )
    `
    
    if _, err := db.Exec(createTable); err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Starting Solana vanity address generator with %d threads...\n", NumThreads)
    startTime = time.Now()
    
    var wg sync.WaitGroup
    for i := 0; i < NumThreads; i++ {
        wg.Add(1)
        go worker(i, &wg)
    }
    
    wg.Wait()
}
