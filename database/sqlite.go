package main

import(
	"databases/sql"
	"fmt"
	"github.com/mattn/go-salite3"
)

type record struct{
	ID int
	Data string
}

func ConnectSQLite(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}
	return db, db.Ping()
}

func ReadBatch(db *sql.DB, lastID int, batchSize int ) ([]Record, error){
	query := "SELECT id, data FROM minha_tabela WHERE id > ? ORDER BY id ASC LIMIT ?"
	rows, err := db.Query(query, lastID, batchSize)
	if err != nil{
		return nil, err
	}
	defer rows.Close()

	var record []Record
	for rows.Next(){
		var r Record
		if err := rows.scan(&r.Data); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}
