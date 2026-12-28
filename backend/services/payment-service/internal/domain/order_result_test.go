package domain

import "testing"

func TestOnlyOrderResultsRequireDurableDelivery(t *testing.T) {
	for name, want := range map[string]bool{
		"PaymentCaptured":          true,
		"PaymentFailed":            true,
		"DuplicateCaptureDetected": true,
		"PaymentAuthorized":        false,
		"PaymentRequiresAction":    false,
		"RefundSucceeded":          false,
		"":                         false,
	} {
		if got := (PaymentDomainEvent{EventType: name}).IsOrderResult(); got != want {
			t.Errorf("IsOrderResult(%q) = %t, want %t", name, got, want)
		}
	}
}
