package main

import (
	"log"
	"net/http"

	"fake-insurance/internal/customer"
	"fake-insurance/internal/database"
)

func main() {
	db, err := database.NewMySQL(
		"root",
		"js06",
		"localhost",
		"3306",
		"fake-insurance",
	)

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	customerRepository := customer.NewMySQLRepository(db)
	customerService := customer.NewService(customerRepository)
	customerHandler := customer.NewHandler(customerService)

	_ = customerService

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc(
		"POST /customers",
		customerHandler.Create,
	)

	mux.HandleFunc(
		"GET /customers/{id}",
		customerHandler.FindByID,
	)

	log.Println("server started on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
