package main

import (
	"fmt"
	"log"
	"net/http"
)

func showForm(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form data", http.StatusBadRequest)
		return
	}

	first := r.FormValue("first_name")
	last := r.FormValue("last_name")

	fmt.Fprintf(w, "Hello, %s %s!", first, last)
}

func main() {
	http.HandleFunc("/", showForm)
	http.HandleFunc("/submit", handleSubmit)

	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}