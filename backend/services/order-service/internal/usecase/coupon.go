package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	"github.com/example/ecommerce-platform/backend/services/order-service/internal/domain"
)

func couponRequest(ctx context.Context, path string, payload any, result any) error {
	base := strings.TrimRight(os.Getenv("ORDER_CMS_URL"), "/")
	if base == "" {
		return domain.ErrTemporarilyUnavailable
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/internal/v1/cms/coupons/"+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", os.Getenv("ORDER_CMS_TOKEN"))
	client := http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return domain.ErrTemporarilyUnavailable
	}
	defer func() { cleanup.Report(resp.Body.Close()) }()
	if resp.StatusCode == 409 || resp.StatusCode == 412 || resp.StatusCode == 422 {
		return domain.ErrCouponUnavailable
	}
	if resp.StatusCode/100 != 2 || json.NewDecoder(resp.Body).Decode(result) != nil {
		return domain.ErrTemporarilyUnavailable
	}
	return nil
}

// CMS owns both the quote and serialized quota enforcement.
func priceCoupon(ctx context.Context, o *domain.Order) error {
	items := make([]map[string]any, 0, len(o.Items))
	for _, i := range o.Items {
		items = append(items, map[string]any{"product_id": i.ProductID, "variant_id": i.VariantID, "seller_id": i.SellerID, "quantity": i.Quantity, "unit_amount": i.UnitAmount, "line_subtotal_amount": i.TotalAmount})
	}
	var quote struct {
		Valid    bool
		ID       string `json:"coupon_id"`
		Discount struct {
			Amount   int64
			Currency string
		}
	}
	err := couponRequest(ctx, "validate", map[string]any{"coupon_code": o.CouponCode, "user_id": o.UserID, "order_id": o.OrderID, "currency": o.Currency, "subtotal_amount": o.SubtotalAmount, "items": items}, &quote)
	if err != nil {
		return err
	}
	d := quote.Discount.Amount
	if !quote.Valid || quote.ID == "" || quote.Discount.Currency != o.Currency || d <= 0 || d > o.SubtotalAmount {
		return domain.ErrCouponUnavailable
	}
	o.CouponID = quote.ID
	o.DiscountAmount = d
	o.TotalAmount = o.SubtotalAmount - d
	return nil
}

type CMSCoupons struct{}

func (CMSCoupons) Redeem(ctx context.Context, o domain.Order) error {
	var receipt struct {
		Coupon   string `json:"coupon_id"`
		Order    string `json:"order_id"`
		User     string `json:"user_id"`
		Discount struct {
			Amount   int64
			Currency string
		}
	}
	err := couponRequest(ctx, "redemptions", map[string]any{"coupon_id": o.CouponID, "order_id": o.OrderID, "user_id": o.UserID, "request_id": o.OrderID, "currency": o.Currency, "discount_amount": o.DiscountAmount}, &receipt)
	if err != nil {
		return err
	}
	if receipt.Coupon != o.CouponID || receipt.Order != o.OrderID || receipt.User != o.UserID || receipt.Discount.Amount != o.DiscountAmount || receipt.Discount.Currency != o.Currency {
		return domain.ErrTemporarilyUnavailable
	}
	return nil
}

func (CMSCoupons) Restore(ctx context.Context, id, user string) error {
	var reply struct{ Success bool }
	if err := couponRequest(ctx, "restore", map[string]string{"order_id": id, "user_id": user}, &reply); err != nil {
		return err
	}
	if !reply.Success {
		return domain.ErrTemporarilyUnavailable
	}
	return nil
}
