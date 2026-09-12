package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"proxy/middleware"
)

func main() {
	portFlag := flag.Int("port", 3000, "server port")
	flag.Parse()

	// setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleProxy)

	port := fmt.Sprintf(":%d", *portFlag)

	// apply middleware to all routes
	wrappedMux := middleware.ApplyMiddleware(
		mux,
		middleware.AddRequestDetailsMiddleware,
		middleware.LogRequestMiddleware,
	)

	err := http.ListenAndServe(port, wrappedMux)
	if err != nil {
		log.Fatal(err)
	}
}

func handleProxy(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{}

	req, err := http.NewRequest(r.Method, r.URL.String(), r.Body)

	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	maps.Copy(req.Header, r.Header)

	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	maps.Copy(w.Header(), resp.Header)

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
