package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/PassportGo/PassportGo/auth"
	"github.com/PassportGo/PassportGo/models"
	"github.com/PassportGo/PassportGo/store"
)

type RegisterHandler struct {
	Store store.UserStore
}

func (h RegisterHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	if err := auth.ValidateRegister(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
	}

	if err := h.Store.Save(r.Context(), user); err != nil {
		if errors.Is(err, store.ErrEmailExists) {
			http.Error(w, "email ja cadastrado", http.StatusConflict) // 409
			return
		}
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("encode response: %v", err)
	} // PasswordHash tem json:"-" → não vaza
}
