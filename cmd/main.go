package main

import (
	"currency-exchange/internal/handler"
	"currency-exchange/internal/mux"
	"currency-exchange/internal/repository"
	"currency-exchange/internal/service"
	"database/sql"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	restMux := mux.NewRestServeMux(http.NewServeMux())
	db := setupDB()

	currencies := repository.NewCurrencyRepository(db)
	currService := service.NewCurrencyService(currencies)
	currHandler := handler.NewCurrenciesHandler(currService)

	restMux.HandleFunc("GET /currencies", currHandler.GetCurrencies)
	restMux.HandleFunc("POST /currencies", currHandler.PostCurrency)
	restMux.HandleFunc("GET /currency/{code}", currHandler.GetCurrency)
	restMux.HandleFunc("GET /currency/", currHandler.GetCurrency)

	rates := repository.NewRateRepository(db)
	rateService := service.NewExchangeRateService(rates, currService)
	ratesHandler := handler.NewExchangeRatesHandler(rateService)

	restMux.HandleFunc("GET /exchangeRates", ratesHandler.GetExchangeRates)
	restMux.HandleFunc("POST /exchangeRates", ratesHandler.PostExchangeRate)
	restMux.HandleFunc("GET /exchangeRate/{codes}", ratesHandler.GetExchangeRate)
	restMux.HandleFunc("GET /exchangeRate/", ratesHandler.GetExchangeRate)
	restMux.HandleFunc("PATCH /exchangeRate/{codes}", ratesHandler.PatchExchangeRate)
	restMux.HandleFunc("PATCH /exchangeRate/", ratesHandler.PatchExchangeRate)

	exchanges := handler.NewExchangeHandler(service.NewExchangeService(rateService))
	restMux.HandleFunc("GET /exchange", exchanges.GetExchange)

	restMux.HandleFunc("/", handler.UnknownResource)

	err := http.ListenAndServe(":8080", restMux)
	if err != nil {
		log.Println("Error starting server:", err)
	}
	_ = db.Close()
}

func setupDB() *sql.DB {
	db, err := sql.Open(
		"sqlite",
		"file:currency_exchange_db.sqlite?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)",
	)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	return db
}
