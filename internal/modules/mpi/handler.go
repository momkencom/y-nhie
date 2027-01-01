package mpi

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

var errRequestTooLarge = errors.New("request body too large")

type store interface {
	CreatePatient(context.Context, CreatePatientInput) (Patient, error)
	GetPatient(context.Context, string) (Patient, error)
	AddIdentifier(context.Context, string, AddIdentifierInput) (Identifier, error)
	ListPatientIdentifiers(context.Context, string) ([]Identifier, error)
	RetireIdentifier(context.Context, string, string) (Identifier, error)
	ResolveIdentifier(context.Context, string, string) (Patient, error)
}

type Handler struct {
	store store
	token string
}

func NewHandler(repository store, token string) *Handler {
	return &Handler{store: repository, token: token}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("POST /mpi/patients", h.authorize(http.HandlerFunc(h.createPatient)))
	mux.Handle("GET /mpi/patients/{patientID}", h.authorize(http.HandlerFunc(h.getPatient)))
	mux.Handle("GET /mpi/patients/{patientID}/identifiers", h.authorize(http.HandlerFunc(h.listPatientIdentifiers)))
	mux.Handle("POST /mpi/patients/{patientID}/identifiers", h.authorize(http.HandlerFunc(h.addIdentifier)))
	mux.Handle("POST /mpi/identifiers/{identifierID}/retire", h.authorize(http.HandlerFunc(h.retireIdentifier)))
	mux.Handle("GET /mpi/identifiers/resolve", h.authorize(http.HandlerFunc(h.resolveIdentifier)))
}

func (h *Handler) authorize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.token == "" {
			mpiError(w, http.StatusServiceUnavailable, "MPI API authentication is not configured")
			return
		}
		header := r.Header.Get("Authorization")
		provided := strings.TrimPrefix(header, "Bearer ")
		if provided == header || len(provided) != len(h.token) || subtle.ConstantTimeCompare([]byte(provided), []byte(h.token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			mpiError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) createPatient(w http.ResponseWriter, r *http.Request) {
	var in CreatePatientInput
	if err := decode(w, r, &in); err != nil {
		writeDecodeError(w, err)
		return
	}
	in.GivenName = strings.TrimSpace(in.GivenName)
	in.FamilyName = strings.TrimSpace(in.FamilyName)
	if err := ValidateCreatePatient(in); err != nil {
		mpiError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	p, err := h.store.CreatePatient(r.Context(), in)
	if err != nil {
		mpiError(w, http.StatusInternalServerError, "patient identity could not be created")
		return
	}
	mpiJSON(w, http.StatusCreated, p)
}

func (h *Handler) getPatient(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("patientID")
	if !uuid(id) {
		mpiError(w, http.StatusBadRequest, "patientID must be a UUID")
		return
	}
	p, err := h.store.GetPatient(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		mpiError(w, http.StatusNotFound, "patient not found")
		return
	}
	if err != nil {
		mpiError(w, http.StatusInternalServerError, "MPI query failed")
		return
	}
	mpiJSON(w, http.StatusOK, p)
}

func (h *Handler) listPatientIdentifiers(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("patientID")
	if !uuid(id) {
		mpiError(w, http.StatusBadRequest, "patientID must be a UUID")
		return
	}
	items, err := h.store.ListPatientIdentifiers(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		mpiError(w, http.StatusNotFound, "patient not found")
		return
	}
	if err != nil {
		mpiError(w, http.StatusInternalServerError, "MPI identifier query failed")
		return
	}
	mpiJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) addIdentifier(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("patientID")
	if !uuid(id) {
		mpiError(w, http.StatusBadRequest, "patientID must be a UUID")
		return
	}
	var in AddIdentifierInput
	if err := decode(w, r, &in); err != nil {
		writeDecodeError(w, err)
		return
	}
	in.System = strings.TrimSpace(in.System)
	in.Value = strings.TrimSpace(in.Value)
	if err := ValidateAddIdentifier(in); err != nil {
		mpiError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	out, err := h.store.AddIdentifier(r.Context(), id, in)
	switch {
	case errors.Is(err, ErrNotFound):
		mpiError(w, http.StatusNotFound, "patient or assigning organization not found")
	case errors.Is(err, ErrConflict):
		mpiError(w, http.StatusConflict, "identifier is already assigned in this namespace")
	case err != nil:
		mpiError(w, http.StatusInternalServerError, "identifier could not be added")
	default:
		mpiJSON(w, http.StatusCreated, out)
	}
}

func (h *Handler) retireIdentifier(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("identifierID")
	if !uuid(id) {
		mpiError(w, http.StatusBadRequest, "identifierID must be a UUID")
		return
	}
	var in RetireIdentifierInput
	if err := decode(w, r, &in); err != nil {
		writeDecodeError(w, err)
		return
	}
	if err := ValidateRetireIdentifier(in); err != nil {
		mpiError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	out, err := h.store.RetireIdentifier(r.Context(), id, in.ValidTo)
	switch {
	case errors.Is(err, ErrNotFound):
		mpiError(w, http.StatusNotFound, "identifier not found")
	case errors.Is(err, ErrConflict):
		mpiError(w, http.StatusConflict, "identifier is already retired or validity range conflicts")
	case err != nil:
		mpiError(w, http.StatusInternalServerError, "identifier could not be retired")
	default:
		mpiJSON(w, http.StatusOK, out)
	}
}

func (h *Handler) resolveIdentifier(w http.ResponseWriter, r *http.Request) {
	system := strings.TrimSpace(r.URL.Query().Get("system"))
	value := strings.TrimSpace(r.URL.Query().Get("value"))
	if system == "" || value == "" {
		mpiError(w, http.StatusBadRequest, "system and value are required")
		return
	}
	p, err := h.store.ResolveIdentifier(r.Context(), system, value)
	if errors.Is(err, ErrNotFound) {
		mpiError(w, http.StatusNotFound, "patient identifier not found")
		return
	}
	if err != nil {
		mpiError(w, http.StatusInternalServerError, "MPI query failed")
		return
	}
	mpiJSON(w, http.StatusOK, p)
}

func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return classifyDecodeError(err)
	}
	var extra any
	if err := d.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("request body must contain exactly one JSON value")
		}
		return classifyDecodeError(err)
	}
	return nil
}

func classifyDecodeError(err error) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return errRequestTooLarge
	}
	return errors.New("request body must be valid JSON with supported fields")
}

func writeDecodeError(w http.ResponseWriter, err error) {
	if errors.Is(err, errRequestTooLarge) {
		mpiError(w, http.StatusRequestEntityTooLarge, "request body exceeds the 1 MiB limit")
		return
	}
	mpiError(w, http.StatusBadRequest, err.Error())
}

func uuid(v string) bool {
	if len(v) != 36 || v[8] != '-' || v[13] != '-' || v[18] != '-' || v[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(v, "-", ""))
	return err == nil
}

func mpiJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func mpiError(w http.ResponseWriter, status int, message string) {
	mpiJSON(w, status, map[string]string{
		"error":     message,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
