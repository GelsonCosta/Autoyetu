package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
    dsn := "host=127.0.0.1 user=user password=password dbname=autoyetu port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
    
    var executions []map[string]any
    db.Raw("SELECT id, status, created_at, workflow_id FROM executions ORDER BY created_at DESC LIMIT 1").Scan(&executions)
    
    if len(executions) == 0 {
        return
    }
    
    workflowID := executions[0]["workflow_id"]
    
    var nodes []map[string]any
    db.Raw("SELECT id, type, name FROM nodes WHERE workflow_id = ?", workflowID).Scan(&nodes)
    
    for _, n := range nodes {
        fmt.Printf("Node: %v (%v) - %v\n", n["id"], n["type"], n["name"])
    }
}
