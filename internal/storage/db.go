// package storage

// import (
//     "database/sql"
//     "encoding/json"
//     "fmt"
//     "io"
//     "os"

//     _ "github.com/mattn/go-sqlite3" // SQLite driver
//     "github.com/yourusername/framework/internal/blockchain"
// )

// // DBStorage represents a database-backed storage implementation
// type DBStorage struct {
//     db *sql.DB
// }

// // NewDBStorage creates a new DBStorage instance
// func NewDBStorage(path string) (*DBStorage, error) {
//     // Open a connection to the SQLite database
//     db, err := sql.Open("sqlite3", path)
//     if err != nil {
//         return nil, fmt.Errorf("failed to open database: %v", err)
//     }

//     // Create the blocks table if it doesn't exist
//     createTableQuery := `
//     CREATE TABLE IF NOT EXISTS blocks (
//         height INTEGER PRIMARY KEY,
//         hash TEXT NOT NULL,
//         data TEXT NOT NULL
//     )`
//     _, err = db.Exec(createTableQuery)
//     if err != nil {
//         return nil, fmt.Errorf("failed to create blocks table: %v", err)
//     }

//     return &DBStorage{db: db}, nil
// }

// // StoreBlock saves a block to the database
// func (db *DBStorage) StoreBlock(block *blockchain.Block) error {
//     // Serialize the block data
//     blockData, err := json.Marshal(block)
//     if err != nil {
//         return fmt.Errorf("failed to serialize block: %v", err)
//     }

//     // Insert the block into the database
//     insertQuery := `
//     INSERT INTO blocks (height, hash, data)
//     VALUES (?, ?, ?)`
//     _, err = db.db.Exec(insertQuery, block.Header.Height, block.Header.Hash, string(blockData))
//     if err != nil {
//         return fmt.Errorf("failed to store block: %v", err)
//     }

//     fmt.Println("Block stored successfully")
//     return nil
// }

// // GetBlockByHeight retrieves a block by its height
// func (db *DBStorage) GetBlockByHeight(height int64) (*blockchain.Block, error) {
//     // Query the block from the database
//     query := `
//     SELECT data FROM blocks WHERE height = ?`
//     row := db.db.QueryRow(query, height)

//     var blockData string
//     err := row.Scan(&blockData)
//     if err == sql.ErrNoRows {
//         return nil, fmt.Errorf("block not found")
//     } else if err != nil {
//         return nil, fmt.Errorf("failed to retrieve block: %v", err)
//     }

//     // Deserialize the block data
//     var block blockchain.Block
//     err = json.Unmarshal([]byte(blockData), &block)
//     if err != nil {
//         return nil, fmt.Errorf("failed to deserialize block: %v", err)
//     }

//     return &block, nil
// }

// // Close closes the database connection
// func (db *DBStorage) Close() error {
//     if err := db.db.Close(); err != nil {
//         return fmt.Errorf("failed to close database: %v", err)
//     }
//     fmt.Println("Database connection closed")
//     return nil
// }

// // Helper functions for file operations (compatible with older Go versions)

// // WriteFile writes data to a file
// func WriteFile(filename string, data []byte, perm os.FileMode) error {
//     f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
//     if err != nil {
//         return err
//     }
//     defer f.Close()

//     _, err = f.Write(data)
//     return err
// }

// // ReadFile reads data from a file
// func ReadFile(filename string) ([]byte, error) {
//     f, err := os.Open(filename)
//     if err != nil {
//         return nil, err
//     }
//     defer f.Close()

//     return io.ReadAll(f)
// }