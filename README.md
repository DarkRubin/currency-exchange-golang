# Currency exchanger by DarkRubin
GoLang implementation

### Description

Simple REST server with CRUD endpoints for currencies and exchange rates. Implemented using only go 1.27 standard library and sqlite driver

### Setup
1. Create `currency_exchange_db.sqlite` file
```shell
touch currency_exchange_db.sqlite
```

2. Run all scripts in ./sql folder

3. Start the server:
```shell
go run cmd/main.go
```
