package fhir

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/momkencom/y-nhie/internal/modules/mpi"
)

type patientStore interface {
	GetPatient(context.Context, string) (mpi.Patient, error)
	ListPatientIdentifiers(context.Context, string) ([]mpi.Identifier, error)
	ResolveIdentifier(context.Context, string, string) (mpi.Patient, error)
}

type Handler struct {
	store patientStore
	token string
}

func NewHandler(repository patientStore, token string) *Handler {
	return &Handler{store: repository, token: token}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /fhir/metadata", h.authorize(http.HandlerFunc(h.metadata)))
	mux.Handle("GET /fhir/Patient", h.authorize(http.HandlerFunc(h.searchPatients)))
	mux.Handle("GET /fhir/Patient/{patientID}", h.authorize(http.HandlerFunc(h.readPatient)))
}

func (h *Handler) authorize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.token == "" {
			writeOutcome(w, http.StatusServiceUnavailable, "security", "FHIR API authentication is not configured")
			return
		}
		header := r.Header.Get("Authorization")
		provided := strings.TrimPrefix(header, "Bearer ")
		if provided == header || len(provided) != len(h.token) || subtle.ConstantTimeCompare([]byte(provided), []byte(h.token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeOutcome(w, http.StatusUnauthorized, "security", "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) metadata(w http.ResponseWriter, _ *http.Request) {
	statement := CapabilityStatement{
		ResourceType: "CapabilityStatement",
		Status:       "active",
		Date:         time.Now().UTC().Format(time.RFC3339),
		Kind:         "instance",
		FHIRVersion:  "4.0.1",
		Format:       []string{"application/fhir+json"},
		Rest: []CapabilityRest{{
			Mode: "server",
			Resource: []CapabilityResource{{
				Type: "Patient",
				Interaction: []CapabilityInteraction{
					{Code: "read"},
					{Code: "search-type"},
				},
				SearchParam: []CapabilitySearchParam{{
					Name:          "identifier",
					Definition:    "http://hl7.org/fhir/SearchParameter/Patient-identifier",
					Type:          "token",
					Documentation: "Exact namespace-scoped identifier search.",
				}},
			}},
		}},
	}
	writeFHIR(w, http.StatusOK, statement)
}

func (h *Handler) readPatient(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("patientID")
	if !validID(id) {
		writeOutcome(w, http.StatusBadRequest, "invalid", "Patient id must be a UUID")
		return
	}
	patient, err := h.store.GetPatient(r.Context(), id)
	if errors.Is(err, mpi.ErrNotFound) {
		writeOutcome(w, http.StatusNotFound, "not-found", "Patient not found")
		return
	}
	if err != nil {
		writeOutcome(w, http.StatusInternalServerError, "processing", "Patient could not be read")
		return
	}
	identifiers, err := h.store.ListPatientIdentifiers(r.Context(), id)
	if err != nil {
		writeOutcome(w, http.StatusInternalServerError, "processing", "Patient identifiers could not be read")
		return
	}
	writeFHIR(w, http.StatusOK, toPatientResource(patient, identifiers))
}

func (h *Handler) searchPatients(w http.ResponseWriter, r *http.Request) {
	for key := range r.URL.Query() {
		if key != "identifier" && key != "_format" {
			writeOutcome(w, http.StatusBadRequest, "invalid", "Unsupported Patient search parameter: "+key)
			return
		}
	}
	values := r.URL.Query()["identifier"]
	if len(values) != 1 {
		writeOutcome(w, http.StatusBadRequest, "invalid", "Search requires exactly one identifier=system|value parameter")
		return
	}
	raw := values[0]
	separator := strings.IndexByte(raw, '|')
	if separator < 1 || separator == len(raw)-1 {
		writeOutcome(w, http.StatusBadRequest, "invalid", "Search requires identifier=system|value")
		return
	}
	system, value := strings.TrimSpace(raw[:separator]), strings.TrimSpace(raw[separator+1:])
	if system == "" || value == "" {
		writeOutcome(w, http.StatusBadRequest, "invalid", "Search requires a non-empty identifier system and value")
		return
	}
	patient, err := h.store.ResolveIdentifier(r.Context(), system, value)
	if errors.Is(err, mpi.ErrNotFound) {
		writeFHIR(w, http.StatusOK, Bundle{ResourceType: "Bundle", Type: "searchset", Total: 0, Entry: []BundleEntry{}})
		return
	}
	if err != nil {
		writeOutcome(w, http.StatusInternalServerError, "processing", "Patient search could not be completed")
		return
	}
	identifiers, err := h.store.ListPatientIdentifiers(r.Context(), patient.ID)
	if err != nil {
		writeOutcome(w, http.StatusInternalServerError, "processing", "Patient identifiers could not be read")
		return
	}
	resource := toPatientResource(patient, identifiers)
	bundle := Bundle{
		ResourceType: "Bundle",
		Type:         "searchset",
		Total:        1,
		Entry: []BundleEntry{{
			Resource: resource,
			Search:   &BundleSearch{Mode: "match"},
		}},
	}
	writeFHIR(w, http.StatusOK, bundle)
}

type CapabilityStatement struct {
	ResourceType string           `json:"resourceType"`
	Status       string            `json:"status"`
	Date         string            `json:"date"`
	Kind         string            `json:"kind"`
	FHIRVersion  string            `json:"fhirVersion"`
	Format       []string          `json:"format"`
	Rest         []CapabilityRest  `json:"rest"`
}

type CapabilityRest struct {
	Mode     string               `json:"mode"`
	Resource []CapabilityResource `json:"resource"`
}

type CapabilityResource struct {
	Type        string                    `json:"type"`
	Interaction []CapabilityInteraction   `json:"interaction"`
	SearchParam []CapabilitySearchParam   `json:"searchParam,omitempty"`
}

type CapabilityInteraction struct {
	Code string `json:"code"`
}

type CapabilitySearchParam struct {
	Name          string `json:"name"`
	Definition    string `json:"definition"`
	Type          string `json:"type"`
	Documentation string `json:"documentation,omitempty"`
}

type PatientResource struct {
	ResourceType    string           `json:"resourceType"`
	ID              string           `json:"id"`
	Active          bool             `json:"active"`
	Identifier      []FHIRIdentifier `json:"identifier,omitempty"`
	Name            []HumanName      `json:"name,omitempty"`
	Gender          string           `json:"gender,omitempty"`
	BirthDate       *string          `json:"birthDate,omitempty"`
	DeceasedBoolean *bool            `json:"deceasedBoolean,omitempty"`
}

type FHIRIdentifier struct {
	Use      string         `json:"use,omitempty"`
	System   string         `json:"system"`
	Value    string         `json:"value"`
	Period   *Period        `json:"period,omitempty"`
	Assigner *FHIRReference `json:"assigner,omitempty"`
}

type Period struct {
	Start *string `json:"start,omitempty"`
	End   *string `json:"end,omitempty"`
}

type HumanName struct {
	Use    string   `json:"use,omitempty"`
	Family string   `json:"family,omitempty"`
	Given  []string `json:"given,omitempty"`
}

type FHIRReference struct {
	Reference string `json:"reference"`
}

type Bundle struct {
	ResourceType string        `json:"resourceType"`
	Type         string        `json:"type"`
	Total        int           `json:"total"`
	Entry        []BundleEntry `json:"entry,omitempty"`
}

type BundleEntry struct {
	Resource PatientResource `json:"resource"`
	Search   *BundleSearch   `json:"search,omitempty"`
}

type BundleSearch struct {
	Mode string `json:"mode"`
}

type OperationOutcome struct {
	ResourceType string         `json:"resourceType"`
	Issue        []OutcomeIssue `json:"issue"`
}

type OutcomeIssue struct {
	Severity    string `json:"severity"`
	Code        string `json:"code"`
	Diagnostics string `json:"diagnostics,omitempty"`
}

func toPatientResource(patient mpi.Patient, identifiers []mpi.Identifier) PatientResource {
	resource := PatientResource{
		ResourceType: "Patient",
		ID:           patient.ID,
		Active:       patient.Status == "active",
		BirthDate:    patient.BirthDate,
	}
	if patient.Status == "deceased" {
		deceased := true
		resource.DeceasedBoolean = &deceased
	}
	gender := strings.ToLower(strings.TrimSpace(valueOrEmpty(patient.AdministrativeGenderCode)))
	switch gender {
	case "male", "female", "other", "unknown":
		resource.Gender = gender
	}
	given := make([]string, 0, 2)
	if strings.TrimSpace(patient.GivenName) != "" {
		given = append(given, patient.GivenName)
	}
	if patient.MiddleName != nil && strings.TrimSpace(*patient.MiddleName) != "" {
		given = append(given, *patient.MiddleName)
	}
	if len(given) > 0 || strings.TrimSpace(patient.FamilyName) != "" {
		resource.Name = []HumanName{{Use: "official", Family: patient.FamilyName, Given: given}}
	}
	for _, identifier := range identifiers {
		item := FHIRIdentifier{
			Use:    identifier.Use,
			System: identifier.System,
			Value:  identifier.Value,
		}
		if identifier.ValidFrom != nil || identifier.ValidTo != nil {
			item.Period = &Period{Start: identifier.ValidFrom, End: identifier.ValidTo}
		}
		if identifier.AssigningOrganizationID != nil {
			item.Assigner = &FHIRReference{Reference: "Organization/" + *identifier.AssigningOrganizationID}
		}
		resource.Identifier = append(resource.Identifier, item)
	}
	return resource
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func validID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}

func writeFHIR(w http.ResponseWriter, status int, resource any) {
	w.Header().Set("Content-Type", "application/fhir+json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resource)
}

func writeOutcome(w http.ResponseWriter, status int, code, diagnostics string) {
	writeFHIR(w, status, OperationOutcome{
		ResourceType: "OperationOutcome",
		Issue: []OutcomeIssue{{
			Severity:    "error",
			Code:        code,
			Diagnostics: diagnostics,
		}},
	})
}
