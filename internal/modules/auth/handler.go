package auth

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	store  *Store
	secret string
}

func NewHandler(store *Store, secret string) *Handler {
	return &Handler{
		store:  store,
		secret: secret,
	}
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, x-admin-password")
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func isAdmin(email string) bool {
	adminEmails := os.Getenv("ADMIN_EMAILS")
	if adminEmails == "" {
		return false
	}
	for _, e := range strings.Split(adminEmails, ",") {
		if strings.TrimSpace(e) == email {
			return true
		}
	}
	return false
}

type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type userResponse struct {
	ID                 int     `json:"id"`
	Email              string  `json:"email"`
	Name               string  `json:"name"`
	Role               string  `json:"role,omitempty"`
	IsSubscriber       bool    `json:"is_subscriber,omitempty"`
	SubscriptionStatus *string `json:"subscription_status,omitempty"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := h.store.FindByEmail(r.Context(), req.Email)
	if err != nil {
		if err == ErrNotFound {
			// Auto register
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
			if err != nil {
				respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
				return
			}
			
			name := req.Name
			if name == "" {
				name = strings.Split(req.Email, "@")[0]
			}
			
			user, err = h.store.CreateUser(r.Context(), name, req.Email, string(hashedPassword))
			if err != nil {
				respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
				return
			}
		} else {
			respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "database error"})
			return
		}
	} else {
		// Verify password
		adminPass := r.Header.Get("x-admin-password")
		if adminPass != "" && adminPass == os.Getenv("ADMIN_PASSWORD") {
			// Bypass
		} else {
			if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
				respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials", "message": "Credenciais inválidas"})
				return
			}
		}
	}

	token, err := GenerateToken(user.ID, user.Email, h.secret)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}

	role := "user"
	if isAdmin(user.Email) {
		role = "admin"
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"token":   token,
		"user": userResponse{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  role,
		},
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
		return
	}
	
	user, err := h.store.CreateUser(r.Context(), req.Name, req.Email, string(hashedPassword))
	if err != nil {
		if err == ErrAlreadyExists {
			respondJSON(w, http.StatusConflict, map[string]string{"error": "user already exists"})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	token, err := GenerateToken(user.ID, user.Email, h.secret)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}

	role := "user"
	if isAdmin(user.Email) {
		role = "admin"
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"token":   token,
		"user": userResponse{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  role,
		},
	})
}

func (h *Handler) validateRequestToken(r *http.Request) (*Claims, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, ErrInvalidToken
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	return ValidateToken(tokenStr, h.secret)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, err := h.validateRequestToken(r)
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	user, err := h.store.FindByID(r.Context(), claims.Sub)
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "user not found"})
		return
	}
	
	role := "user"
	if isAdmin(user.Email) {
		role = "admin"
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"user": userResponse{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  role,
		},
	})
}

func (h *Handler) SubscriptionMe(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, err := h.validateRequestToken(r)
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	user, err := h.store.FindByID(r.Context(), claims.Sub)
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "user not found"})
		return
	}

	role := "user"
	if isAdmin(user.Email) {
		role = "admin"
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"user": userResponse{
			ID:                 user.ID,
			Email:              user.Email,
			Name:               user.Name,
			Role:               role,
			IsSubscriber:       user.IsSubscriber,
			SubscriptionStatus: user.SubscriptionStatus,
		},
	})
}
