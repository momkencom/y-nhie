package mpi

import (
	"testing"
	"time"
)

func TestValidateCreatePatient(t *testing.T) {
	cases := []struct {
		name    string
		input   CreatePatientInput
		wantErr bool
	}{
		{name: "valid", input: CreatePatientInput{GivenName: "Amina", FamilyName: "Saleh"}},
		{name: "missing given name", input: CreatePatientInput{FamilyName: "Saleh"}, wantErr: true},
		{name: "missing family name", input: CreatePatientInput{GivenName: "Amina"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCreatePatient(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateAddIdentifier(t *testing.T) {
	from := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2019, 1, 2, 0, 0, 0, 0, time.UTC)
	if err := ValidateAddIdentifier(AddIdentifierInput{System: "urn:test:local", Value: "A-1"}); err != nil {
		t.Fatalf("valid identifier rejected: %v", err)
	}
	if err := ValidateAddIdentifier(AddIdentifierInput{System: "urn:test:local", Value: "A-1", ValidFrom: &from, ValidTo: &to}); err == nil {
		t.Fatal("expected invalid validity range")
	}
}

func TestNormalizeIdentifier(t *testing.T) {
	if got := normalizeIdentifier("  ab  12-c "); got != "AB12-C" {
		t.Fatalf("normalizeIdentifier=%q", got)
	}
}
