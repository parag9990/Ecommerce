package usecase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/ecommerce-platform/backend/services/order-service/internal/domain"
)

func TestCouponBeforePayment(t *testing.T) {
	redemptions := 0
	discount := int64(30)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if body["order_id"] != "ord_1" || body["user_id"] != "user_1" {
			t.Error("incorrect redemption identity")
		}
		switch r.URL.Path {
		case "/internal/v1/cms/coupons/validate":
			if body["subtotal_amount"] != float64(299) {
				t.Error("expected current subtotal")
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"valid": true, "coupon_id": "c1", "discount": map[string]any{"currency": "INR", "amount": discount}}); err != nil {
				t.Error(err)
			}
		case "/internal/v1/cms/coupons/redemptions":
			if body["discount_amount"] != float64(30) {
				t.Error("unexpected discount")
			}
			redemptions++
			body["discount"] = map[string]any{"amount": 30, "currency": "INR"}
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	t.Setenv("ORDER_CMS_URL", server.URL)
	o := domain.Order{CouponCode: "QA", UserID: "user_1", OrderID: "ord_1", Currency: "INR", SubtotalAmount: 299, TotalAmount: 299}
	ctx := context.Background()
	if err := priceCoupon(ctx, &o); err != nil || o.TotalAmount != 269 || redemptions != 0 {
		t.Fatalf("invalid quote: %v", err)
	}
	if err := (CMSCoupons{}).Redeem(ctx, o); err != nil || redemptions != 1 {
		t.Fatalf("redeem %v", err)
	}
	for _, discount = range []int64{0, -1, 300} {
		if priceCoupon(ctx, &o) == nil {
			t.Errorf("accepted invalid discount %d", discount)
		}
	}
	discount = 299
	if err := priceCoupon(ctx, &o); err != nil || o.TotalAmount != 0 || o.CouponID != "c1" {
		t.Fatalf("free quote failed: %v", err)
	}
}
