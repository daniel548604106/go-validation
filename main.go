package main

import (
	"net/http"

	"github.com/daniel548604106/go-validation/internal/user"
)

func main() {
	// Root endpoint
	http.HandleFunc("/", handleRequest)
	
	http.HandleFunc("/user", user.HandleUser)                   
	http.HandleFunc("/user/go-playground", user.HandleUserWithGoPlayground)  
	http.HandleFunc("/user/ozzo", user.HandleUserWithOzzo)
	http.HandleFunc("/user/zog", user.HandleUserWithZog)     
	http.HandleFunc("/post/zog", user.HandlePostWithZog)     

	http.ListenAndServe(":8080", nil)
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello, World!"))
}
