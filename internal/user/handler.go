package user

import (
	"encoding/json"
	"net/http"
)

// HandleUserWithGoPlayground demonstrates validation using go-playground/validator
// This approach uses struct tags for declarative validation
func HandleUserWithGoPlayground(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user GoPlaygroundUser
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate using go-playground/validator (struct tags)
	if err := ValidateUser(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validation passed
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User validated successfully using go-playground/validator",
		"name":    user.Name,
		"email":   user.Email,
	})
}

// HandleUserWithOzzo demonstrates validation using ozzo-validation
// This approach uses programmatic validation rules
func HandleUserWithOzzo(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user OzzoUser
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := user.OzzoValidateUser(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validation passed
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User validated successfully using ozzo-validation",
		"name":    user.Name,
		"email":   user.Email,
	})
}


func HandlePostWithZog(w http.ResponseWriter, r *http.Request){
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var post ZogPost
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	err := post.ZogValidatePost()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Post validated successfully using zog validation",
	})
}

// HandleUserWithZog demonstrates validation using zog validation
// This approach uses schema-based validation (rules defined separately from struct)
func HandleUserWithZog(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user ZogUser
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate using zog validation (schema-based)
	if err := user.ZogValidateUser(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validation passed
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User validated successfully using zog validation",
		"name":    user.Name,
		"email":   user.Email,
	})
}

// HandleUser is the original handler - now uses go-playground by default
func HandleUser(w http.ResponseWriter, r *http.Request) {
	HandleUserWithGoPlayground(w, r)
}