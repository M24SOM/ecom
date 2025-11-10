package user

import (
	"net/http"

	"github.com/gorilla/mux"
)

import (
	"database/sql"
)

type Handler struct {
	// Add necessary fields like DB connection if needed
	store  *types.UserStore

}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.handleLogin).Methods("POST")
	router.HandleFunc("/register", h.handleRegister).Methods("POST")
	// Add more user-related routes here
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	// Handle user login
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	// get json payload
	// check if user exists
	// if it not exists, store user in db
	var payload types.RegisterUserPayload
	if err := utils.ParseJSON(r, &payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
		return
	}
}
