package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	ID      int    `json:"id"`
	Owner   string `json:"owner"`
	Content string `json:"content"`
}

var documents = []User{
	{ID: 1, Owner: "userA", Content: "A's secret"},
	{ID: 2, Owner: "userB", Content: "B's secret"},
}

func get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	username := r.URL.Query().Get("username")

	// admin can access entire data
	if username == "admin" {
		json.NewEncoder(w).Encode(documents)
		return
	}

	for _, doc := range documents {
		if doc.Owner == username {
			json.NewEncoder(w).Encode(doc)
			return
		}
	}

	w.WriteHeader(http.StatusForbidden)
	fmt.Fprint(w, "No Username Found")

}

func main() {
	http.HandleFunc("/", get)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
