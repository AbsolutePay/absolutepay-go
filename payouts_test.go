package absolutepay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestPayoutsCreateSendsFeeMode(t *testing.T) {
	c, cap := newStub(t, 202, `{"merchantBatchNo":"po_1","status":"PENDING","subOrders":[{"fee":"0.10","feeMode":"recipient"}]}`)
	_, err := c.Payouts.Create(context.Background(), PayoutParams{
		Items:   []PayoutItem{{RecipientAddress: "T1", Chain: "TRX", Amount: Money{Amount: "5.00", Currency: "USDT"}}},
		FeeMode: FeeModeRecipient,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cap.method != http.MethodPost || cap.path != "/v1/payouts" {
		t.Fatalf("bad request: %s %s", cap.method, cap.path)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(cap.body), &body); err != nil {
		t.Fatal(err)
	}
	if body["feeMode"] != "recipient" {
		t.Fatalf("feeMode = %v, body %s", body["feeMode"], cap.body)
	}
	if items, _ := body["items"].([]any); len(items) != 1 {
		t.Fatalf("items not sent: %s", cap.body)
	}
}

func TestPayoutsCreateOmitsDefaultFeeMode(t *testing.T) {
	c, cap := newStub(t, 202, `{"merchantBatchNo":"po_1"}`)
	_, err := c.Payouts.Create(context.Background(), PayoutParams{
		Items: []PayoutItem{{RecipientAddress: "T1", Chain: "TRX", Amount: Money{Amount: "5", Currency: "USDT"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(cap.body), &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["feeMode"]; ok {
		t.Fatalf("feeMode should be omitted when empty: %s", cap.body)
	}
}

func TestPayoutsCreateAmountBelowFee(t *testing.T) {
	c, _ := newStub(t, 400, `{"type":"about:blank","title":"amount does not cover the fee","status":400,"code":"amount_below_fee"}`)
	_, err := c.Payouts.Create(context.Background(), PayoutParams{
		Items:   []PayoutItem{{RecipientAddress: "T1", Chain: "TRX", Amount: Money{Amount: "0.01", Currency: "USDT"}}},
		FeeMode: FeeModeRecipient,
	})
	var apErr *Error
	if !errors.As(err, &apErr) || apErr.Status != 400 || apErr.Code != "amount_below_fee" {
		t.Fatalf("want *Error amount_below_fee/400, got %v", err)
	}
}
