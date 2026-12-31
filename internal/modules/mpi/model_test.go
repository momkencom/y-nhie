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

func stringPointer(value string) *string {
	return &value
}
