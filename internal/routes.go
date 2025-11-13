package api

import "net/http"

func SetupRoutes() *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("salam ay brat!"))
    })
    return mux
}
