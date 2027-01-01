package mpi

import (
	"errors"
	"strings"
	"time"
)

type Patient struct {
	ID                       string    `json:"id"`
	Status                   string    `json:"status"`
	GivenName                string    `json:"givenName"`
	MiddleName               *string   `json:"middleName,omitempty"`
	FamilyName               string    `json:"familyName"`
	BirthDate                *string   `json:"birthDate,omitempty"`
	AdministrativeGenderCode *string   `json:"administrativeGenderCode,omitempty"`
	CreatedAt                time.Time `json:"createdAt"`
}

type Identifier struct {
	ID                          string    `json:"id"`
	PatientID                   string    `json:"patientId"`
	System                      string    `json:"system"`
	Value                       string    `json:"value"`
	Use                         string    `json:"use"`
	AssigningOrganizationID     *string   `json:"assigningOrganizationId,omitempty"`
	NormalizationProfileVersion int       `json:"normalizationProfileVersion"`
	ValidFrom                   *string   `json:"validFrom,omitempty"`
	ValidTo                     *string   `json:"validTo,omitempty"`
	CreatedAt                   time.Time `json:"createdAt"`
}

type CreatePatientInput struct {
	GivenName                string  `json:"givenName"`
	MiddleName               *string `json:"middleName,omitempty"`
	FamilyName               string  `json:"familyName"`
	BirthDate                *string `json:"birthDate,omitempty"`
	AdministrativeGenderCode *string `json:"administrativeGenderCode,omitempty"`
}

type AddIdentifierInput struct {
	System                  string  `json:"system"`
	Value                   string  `json:"value"`
	Use                     string  `json:"use,omitempty"`
	AssigningOrganizationID *string `json:"assigningOrganizationId,omitempty"`
	ValidFrom               *string `json:"validFrom,omitempty"`
	ValidTo                 *string `json:"validTo,omitempty"`
}

type RetireIdentifierInput struct {
	ValidTo string `json:"validTo"`
}

func ValidateCreatePatient(v CreatePatientInput) error {
	if len(strings.TrimSpace(v.GivenName)) < 1 || len(strings.TrimSpace(v.GivenName)) > 200 {
		return errors.New("givenName must contain between 1 and 200 characters")
	}
	if len(strings.TrimSpace(v.FamilyName)) < 1 || len(strings.TrimSpace(v.FamilyName)) > 200 {
		return errors.New("familyName must contain between 1 and 200 characters")
	}
	if v.MiddleName != nil && len(strings.TrimSpace(*v.MiddleName)) > 200 {
		return errors.New("middleName must not exceed 200 characters")
	}
	if v.BirthDate != nil && !validDate(*v.BirthDate) {
		return errors.New("birthDate must use YYYY-MM-DD format")
	}
	if v.AdministrativeGenderCode != nil && (len(strings.TrimSpace(*v.AdministrativeGenderCode)) < 1 || len(strings.TrimSpace(*v.AdministrativeGenderCode)) > 64) {
		return errors.New("administrativeGenderCode must contain between 1 and 64 characters")
	}
	return nil
}

func ValidateAddIdentifier(v AddIdentifierInput) error {
	if len(strings.TrimSpace(v.System)) < 1 || len(strings.TrimSpace(v.System)) > 500 {
		return errors.New("system must contain between 1 and 500 characters")
	}
	if len(strings.TrimSpace(v.Value)) < 1 || len(strings.TrimSpace(v.Value)) > 200 {
		return errors.New("value must contain between 1 and 200 characters")
	}
	if v.Use == "" {
		v.Use = "usual"
	}
	switch v.Use {
	case "usual", "official", "temp", "secondary", "old":
	default:
		return errors.New("unsupported identifier use")
	}
	if v.ValidFrom != nil && !validDate(*v.ValidFrom) {
		return errors.New("validFrom must use YYYY-MM-DD format")
	}
	if v.ValidTo != nil && !validDate(*v.ValidTo) {
		return errors.New("validTo must use YYYY-MM-DD format")
	}
	if v.ValidFrom != nil && v.ValidTo != nil && *v.ValidTo < *v.ValidFrom {
		return errors.New("validTo must not be before validFrom")
	}
	return nil
}

func ValidateRetireIdentifier(v RetireIdentifierInput) error {
	if !validDate(v.ValidTo) {
		return errors.New("validTo must use YYYY-MM-DD format")
	}
	return nil
}

func validDate(value string) bool {
	parsed, err := time.Parse(time.DateOnly, value)
	return err == nil && parsed.Format(time.DateOnly) == value
}

func normalizeIdentifier(value, rule string) (string, error) {
	switch rule {
	case "exact":
		return strings.TrimSpace(value), nil
	default:
		return "", errors.New("unsupported identifier normalization rule")
	}
}
