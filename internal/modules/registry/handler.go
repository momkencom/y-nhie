package registry

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type store interface {
	CreateOrganization(context.Context, Organization) (Organization, error)
	ListOrganizations(context.Context, int, int) ([]Organization, error)
	GetOrganization(context.Context, string) (Organization, error)
	CreateFacility(context.Context, string, Facility) (Facility, error)
	ListFacilities(context.Context, string, int, int) ([]Facility, error)
}

type Handler struct {
	store store
	token string
}

func NewHandler(repository store, token string) *Handler {
	return &Handler{store: repository, token: token}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /organizations", h.authorize(http.HandlerFunc(h.listOrganizations)))
	mux.Handle("POST /organizations", h.authorize(http.HandlerFunc(h.createOrganization)))
	mux.Handle("GET /organizations/{organizationID}/facilities", h.authorize(http.HandlerFunc(h.listFacilities)))
	mux.Handle("POST /organizations/{organizationID}/facilities", h.authorize(http.HandlerFunc(h.createFacility)))
}

func (h *Handler) authorize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.token == "" {
			writeError(w, http.StatusServiceUnavailable, "registry API authentication is not configured")
			return
		}
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if provided == r.Header.Get("Authorization") || len(provided) != len(h.token) ||
			subtle.ConstantTimeCompare([]byte(provided), []byte(h.token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) listOrganizations(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	items, err := h.store.ListOrganizations(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "registry query failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (h *Handler) createOrganization(w http.ResponseWriter, r *http.Request) {
	var input Organization
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if err := ValidateOrganization(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	item, err := h.store.CreateOrganization(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "organization could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) listFacilities(w http.ResponseWriter, r *http.Request) {
	organizationID := r.PathValue("organizationID")
	if !validUUID(organizationID) {
		writeError(w, http.StatusBadRequest, "organizationID must be a UUID")
		return
	}
	if _, err := h.store.GetOrganization(r.Context(), organizationID); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "organization not found")
		} else {
			writeError(w, http.StatusInternalServerError, "registry query failed")
		}
		return
	}
	limit, offset := pagination(r)
	items, err := h.store.ListFacilities(r.Context(), organizationID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "registry query failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (h *Handler) createFacility(w http.ResponseWriter, r *http.Request) {
	organizationID := r.PathValue("organizationID")
	if !validUUID(organizationID) {
		writeError(w, http.StatusBadRequest, "organizationID must be a UUID")
		return
	}
	if _, err := h.store.GetOrganization(r.Context(), organizationID); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "organization not found")
		} else {
			writeError(w, http.StatusInternalServerError, "registry query failed")
		}
		return
	}
	var input Facility
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if err := ValidateFacility(input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	item, err := h.store.CreateFacility(r.Context(), organizationID, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "facility could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	compact := strings.ReplaceAll(value, "-", "")
	if len(compact) != 32 {
		return false
	}
	_, err := hex.DecodeString(compact)
	return err == nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return errors.New("request body must be valid JSON with supported fields")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain exactly one JSON value")
	}
	return nil
}

func pagination(r *http.Request) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message, "timestamp": time.Now().UTC().Format(time.RFC3339)})
}
