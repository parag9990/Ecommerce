package usecase

import (
	"testing"

	"github.com/example/ecommerce-platform/backend/services/auth-service/internal/domain"
)

func TestLoginFactorBinding(t *testing.T) {
	a := VerifyPasswordOutput{Email: "admin@example.com", EmailVerified: true, AccountID: "account"}
	f := VerifyOTPOutput{Target: a.Email, Channel: domain.OTPChannelEmail, Purpose: domain.OTPPurposeLogin}
	if !matchesLoginFactor(a, f) {
		t.Fatal("valid login rejected")
	}
	other := "other"
	for i := 0; i < 5; i++ {
		b, g := a, f
		switch i {
		case 0:
			b.EmailVerified = false
		case 1:
			g.Target = "other@example.com"
		case 2:
			g.Purpose = domain.OTPPurposePasswordReset
		case 3:
			g.Channel = domain.OTPChannelPhone
		case 4:
			g.AccountID = &other
		}
		if matchesLoginFactor(b, g) {
			t.Fatalf("accepted mismatched factor %d", i)
		}
	}
}
