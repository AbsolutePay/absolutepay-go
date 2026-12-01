package absolutepay

import (
	"context"
	"errors"
	"testing"
)

// Preview must forward chain and require it for withdrawal/payout previews.
func TestFeesPreviewForwardsChain(t *testing.T) {
	c, cap := newStub(t, 200, `{"amount":"4.000000","currency":"USDT","paymentType":"WITHDRAWAL","fee":"0.10","net":"4.000000","feeMode":"sender","debit":"4.100000"}`)
	fp, err := c.Fees.Preview(context.Background(), FeePreviewParams{Amount: "4.000000", Currency: "USDT", PaymentType: PaymentWithdrawal, Chain: "MATIC"})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	want := "/v1/fees/preview?amount=4.000000&chain=MATIC&currency=USDT&paymentType=WITHDRAWAL"
	if cap.path != want {
		t.Fatalf("path = %q, want %q", cap.path, want)
	}
	if fp.FeeMode != FeeModeSender || fp.Debit != "4.100000" || fp.Net != "4.000000" {
		t.Fatalf("decoded preview = %+v", fp)
	}
}

func TestFeesPreviewForwardsFeeMode(t *testing.T) {
	c, cap := newStub(t, 200, `{"amount":"4","currency":"USDT","paymentType":"PAYOUT","fee":"0.10","net":"3.90","feeMode":"recipient","debit":"4"}`)
	fp, err := c.Fees.Preview(context.Background(), FeePreviewParams{Amount: "4", Currency: "USDT", PaymentType: PaymentPayout, Chain: "TRX", FeeMode: FeeModeRecipient})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	want := "/v1/fees/preview?amount=4&chain=TRX&currency=USDT&feeMode=recipient&paymentType=PAYOUT"
	if cap.path != want {
		t.Fatalf("path = %q, want %q", cap.path, want)
	}
	if fp.FeeMode != FeeModeRecipient || fp.Debit != "4" || fp.Net != "3.90" {
		t.Fatalf("decoded preview = %+v", fp)
	}
}

func TestFeesPreviewChainRequired(t *testing.T) {
	c, cap := newStub(t, 200, `{}`)
	for _, pt := range []PaymentType{PaymentWithdrawal, PaymentPayout} {
		_, err := c.Fees.Preview(context.Background(), FeePreviewParams{Amount: "4", Currency: "USDT", PaymentType: pt})
		var apErr *Error
		if !errors.As(err, &apErr) || apErr.Code != "chain_required" || apErr.Status != 400 {
			t.Fatalf("%s: want *Error chain_required/400, got %v", pt, err)
		}
	}
	if cap.method != "" {
		t.Fatalf("no HTTP request should be made, got method %q", cap.method)
	}
}

func TestFeesPreviewOmitsChainForPayIn(t *testing.T) {
	c, cap := newStub(t, 200, `{"amount":"4","currency":"USDT","paymentType":"CHECKOUT","fee":"0.04","net":"3.96"}`)
	fp, err := c.Fees.Preview(context.Background(), FeePreviewParams{Amount: "4", Currency: "USDT"})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	want := "/v1/fees/preview?amount=4&currency=USDT"
	if cap.path != want {
		t.Fatalf("path = %q, want %q", cap.path, want)
	}
	if fp.FeeMode != "" || fp.Debit != "" {
		t.Fatalf("pay-in preview should carry no payout fields: %+v", fp)
	}
}
