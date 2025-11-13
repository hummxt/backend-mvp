package main

import (
    "log"
    "net/http"
    "myapp/internal/api"
    "myapp/internal/config"
    "myapp/internal/database"
)

func main() {
    config.Load()
    database.Connect()

    router := api.SetupRoutes()
    log.Println("server aktivdi 7827 portunda")
    http.ListenAndServe(":7827", router)
}
