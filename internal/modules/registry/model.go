package registry

import (
	"errors"
	"strings"
)

type Organization struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Active    bool   `json:"active"`
	CreatedAt string `json:"createdAt,omitempty"`
}

type Facility struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Active         bool   `json:"active"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

var organizationTypes = map[string]struct{}{
	"government": {}, "healthcare_provider": {}, "payer": {},
	"public_health": {}, "laboratory": {}, "pharmacy": {}, "other": {},
}

var facilityTypes = map[string]struct{}{
	"hospital": {}, "clinic": {}, "laboratory": {}, "pharmacy": {},
	"imaging_center": {}, "public_health_center": {}, "other": {},
}

func ValidateOrganization(v Organization) error {
	if len(strings.TrimSpace(v.Name)) < 2 || len(strings.TrimSpace(v.Name)) > 200 {
		return errors.New("name must contain between 2 and 200 characters")
	}
	if _, ok := organizationTypes[v.Type]; !ok {
		return errors.New("unsupported organization type")
	}
	return nil
}

func ValidateFacility(v Facility) error {
	if len(strings.TrimSpace(v.Name)) < 2 || len(strings.TrimSpace(v.Name)) > 200 {
		return errors.New("name must contain between 2 and 200 characters")
	}
	if _, ok := facilityTypes[v.Type]; !ok {
		return errors.New("unsupported facility type")
	}
	return nil
}
