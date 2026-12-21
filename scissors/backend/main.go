package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// connecting to Mysql
	sqlDB, err := sql.Open("mysql", "username:password@tcp(localhost:3306)/url_shortener")
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	// Verify database connection
	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}
	// 2. Create the MySQL adapter
	adapter := NewMySQLAdapter(sqlDB)

	// 3. Inject adapter into service
	service := NewURLService(adapter)

	// 4. Inject service into Handler
	handler := &Handler{
		service: service,
	}
	// 5. Register routes
	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", handler.createHandler)
	mux.HandleFunc("/retrieve", handler.retrieveHandler)
	mux.HandleFunc("/update", handler.updateHandler)
	mux.HandleFunc("/delete", handler.deleteHandler)

	// 6. Start server
	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
