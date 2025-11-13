package main

import (
    "log"
    "net/http"

    "backend-mvp/internal"
)

func main() {
    router := api.SetupRoutes()
    log.Println("7827 portunda aktiv")
    http.ListenAndServe(":7827", router)
}