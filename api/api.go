package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"goTour/api/service"
	"goTour/api/types"
	"log"
	"net/http"
)

// Handlers is the HTTP layer: one method per endpoint.
type Handlers interface {
	HealthCheck(w http.ResponseWriter, req *http.Request)
	GetUser(w http.ResponseWriter, req *http.Request)
	CreateUser(w http.ResponseWriter, req *http.Request)
}

// apiHandler implements Handlers. It holds the services it calls; the
// ResponseWriter and Request come in per call.
type apiHandler struct {
	userService service.UserService
}

// Compile-time check that *apiHandler satisfies Handlers.
var _ Handlers = (*apiHandler)(nil)

func NewHandlers(userService service.UserService) Handlers {
	return &apiHandler{userService: userService}
}

func (h *apiHandler) HealthCheck(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "ok")
}


//createUser

// GetUser handles GET /api/getUser?email=...
func (h *apiHandler) GetUser(w http.ResponseWriter, req *http.Request) {
	email := req.URL.Query().Get("email")

	user, err := h.userService.GetUser(req.Context(), email)
	switch {
	case errors.Is(err, service.ErrEmailRequired):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, service.ErrUserNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case err != nil:
		log.Printf("GetUser: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("GetUser: encode response: %v", err)
	}
}

func (h *apiHandler) CreateUser(w http.ResponseWriter, req *http.Request) {
	var user types.User

	if err := json.NewDecoder(req.Body).Decode(&user); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	 err := h.userService.CreateUser(req.Context(), user)


	switch {
		case err != nil:
			log.Printf("CreateUser: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
	}

	w.Header().Set("Content-Type", "application/json") 
	w.WriteHeader(http.StatusCreated)
	
}


func New(userService service.UserService) error {
	h := NewHandlers(userService)

	server := http.DefaultServeMux
	server.HandleFunc("GET /api/health", h.HealthCheck)
	server.HandleFunc("GET /api/getUser", h.GetUser)
	server.HandleFunc("POST /api/createUser", h.CreateUser)
	server.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {

		if req.Method != http.MethodGet {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("not allowed"))
			return

		}
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		fmt.Fprintf(w, "Welcome to the home page!")
	})

	return http.ListenAndServe(":8000", nil)
}
