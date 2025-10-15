package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func GetUser(w http.ResponseWriter, r *http.Request) {
	userId, _ := strconv.Atoi(r.URL.Path[len("/user/"):])
	users := map[int]struct {
		Name string
		Age  int
	}{
		1: {"Alice", 30},
		2: {"Bob", 25},
	}
	user, ok := users[userId]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"message": "User not found"})
		return
	}
	json.NewEncoder(w).Encode(user)
}
func main() {
	http.HandleFunc("/user/", GetUser)
	http.ListenAndServe(":3000", nil)
}
