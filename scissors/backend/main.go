package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 1. Read database configuration
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" || dbPort == "" || dbUser == "" ||
		dbPassword == "" || dbName == "" {
		log.Fatal("Missing database environment variables")
	}

	// 2. Connect to MySQL
	config := mysql.Config{
		User:      dbUser,
		Passwd:    dbPassword,
		Net:       "tcp",
		Addr:      net.JoinHostPort(dbHost, dbPort),
		DBName:    dbName,
		ParseTime: true,
	}

	sqlDB, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	// 3. Create MySQL adapter
	adapter := NewMySQLAdapter(sqlDB)

	// 4. Inject adapter into service
	service := NewURLService(adapter)

	// 5. Inject service into Handler
	handler := &Handler{
		service: service,
		counter: adapter,
	}

	// 6. Register routes
	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", handler.createHandler)
	mux.HandleFunc("/retrieve", handler.retrieveHandler)
	mux.HandleFunc("/update", handler.updateHandler)
	mux.HandleFunc("/delete", handler.deleteHandler)
	mux.HandleFunc("GET /r/{code}", handler.redirectHandler)

	// Frontend
	mux.Handle("/", http.FileServer(http.Dir("frontend")))

	// 7. Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
