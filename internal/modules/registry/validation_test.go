package registry

import "testing"

func TestValidateOrganization(t *testing.T) {
	tests := []struct {
		name    string
		input   Organization
		wantErr bool
	}{
		{name: "valid", input: Organization{Name: "Ministry Hospital", Type: "healthcare_provider"}},
		{name: "blank name", input: Organization{Type: "government"}, wantErr: true},
		{name: "unknown type", input: Organization{Name: "Clinic", Type: "unknown"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOrganization(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateOrganization() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFacility(t *testing.T) {
	tests := []struct {
		name    string
		input   Facility
		wantErr bool
	}{
		{name: "valid", input: Facility{Name: "Central Clinic", Type: "clinic"}},
		{name: "blank name", input: Facility{Type: "clinic"}, wantErr: true},
		{name: "unknown type", input: Facility{Name: "Unit", Type: "unknown"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFacility(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateFacility() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
