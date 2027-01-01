package mpi

import "testing"

func TestValidateCreatePatient(t *testing.T) {
	cases := []struct {
		name    string
		input   CreatePatientInput
		wantErr bool
	}{
		{name: "valid", input: CreatePatientInput{GivenName: "Amina", FamilyName: "Saleh"}},
		{name: "missing given name", input: CreatePatientInput{FamilyName: "Saleh"}, wantErr: true},
		{name: "missing family name", input: CreatePatientInput{GivenName: "Amina"}, wantErr: true},
		{name: "valid date only", input: CreatePatientInput{GivenName: "Amina", FamilyName: "Saleh", BirthDate: stringPointer("1992-04-17")}},
		{name: "timestamp rejected", input: CreatePatientInput{GivenName: "Amina", FamilyName: "Saleh", BirthDate: stringPointer("1992-04-17T00:00:00Z")}, wantErr: true},
		{name: "invalid calendar date", input: CreatePatientInput{GivenName: "Amina", FamilyName: "Saleh", BirthDate: stringPointer("1992-02-30")}, wantErr: true},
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
	if err := ValidateAddIdentifier(AddIdentifierInput{System: "urn:test:local", Value: "A-1", ValidFrom: stringPointer("2020-01-02"), ValidTo: stringPointer("2020-01-03")}); err != nil {
		t.Fatalf("valid identifier rejected: %v", err)
	}
	if err := ValidateAddIdentifier(AddIdentifierInput{System: "urn:test:local", Value: "A-1", ValidFrom: stringPointer("2020-01-03"), ValidTo: stringPointer("2020-01-02")}); err == nil {
		t.Fatal("expected invalid validity range")
	}
	if err := ValidateAddIdentifier(AddIdentifierInput{System: "urn:test:local", Value: "A-1", ValidFrom: stringPointer("2020-13-01")}); err == nil {
		t.Fatal("expected invalid date rejection")
	}
}

func TestValidateRetireIdentifier(t *testing.T) {
	if err := ValidateRetireIdentifier(RetireIdentifierInput{ValidTo: "2026-12-31"}); err != nil {
		t.Fatalf("valid retirement date rejected: %v", err)
	}
	if err := ValidateRetireIdentifier(RetireIdentifierInput{ValidTo: "2026-02-30"}); err == nil {
		t.Fatal("invalid calendar date accepted")
	}
}

func TestNormalizeIdentifierIsNamespaceConservative(t *testing.T) {
	got, err := normalizeIdentifier(" MiX- AbC ", "exact")
	if err != nil {
		t.Fatal(err)
	}
	if got != "MiX- AbC" {
		t.Fatalf("normalized value=%q want case/internal whitespace preserved", got)
	}
	if _, err := normalizeIdentifier("ABC", "uppercase"); err == nil {
		t.Fatal("unsupported normalization rule accepted")
	}
}

func stringPointer(value string) *string {
	return &value
}
