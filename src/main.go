package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/shun944/shopping_app/api"
)

var (
	dbUser = "root"
	dbPass = "password"
	dbName = "shopping_app"
	dbConn = fmt.Sprintf("%s:%s@tcp(localhost:3307)/%s?parseTime=true", dbUser, dbPass, dbName)
)

func main() {
	db, err := sql.Open("mysql", dbConn)
	if err != nil {
		log.Println("fail to connect to db:", err)
		return
	}

	r := api.NewRouter(db)

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
