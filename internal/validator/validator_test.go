package validator_test

import (
	"testing"

	"github.com/DextaAfrica/Backend/internal/validator"
)

type TestDTO struct {
	Slug  string `json:"slug" validate:"required,slug"`
	Email string `json:"email" validate:"required,email"`
}

func TestValidatorSlugAndEmailSuccess(t *testing.T) {
	dto := TestDTO{
		Slug:  "prime-estate-lagos",
		Email: "info@dextaafrica.com",
	}

	appErr := validator.Struct(dto)
	if appErr != nil {
		t.Fatalf("unexpected validation error: %v", appErr)
	}
}

func TestValidatorSlugFailure(t *testing.T) {
	dto := TestDTO{
		Slug:  "Invalid_Slug!123",
		Email: "info@dextaafrica.com",
	}

	appErr := validator.Struct(dto)
	if appErr == nil {
		t.Fatal("expected error for invalid slug, got nil")
	}
	if appErr.Fields["slug"] == "" {
		t.Errorf("expected field error for 'slug', got %v", appErr.Fields)
	}
}

func TestSanitizeCSVField(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"Ada Lovelace", "Ada Lovelace"},
		{"+2348011223344", "+2348011223344"},
		{"=CMD|' /C calc'!A0", "'=CMD|' /C calc'!A0"},
		{"@SUM(1+1)", "'@SUM(1+1)"},
		{"-1+1", "'-1+1"},
		{"\tcmd", "'\tcmd"},
	}
	for _, tc := range cases {
		if got := validator.SanitizeCSVField(tc.in); got != tc.want {
			t.Errorf("SanitizeCSVField(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
