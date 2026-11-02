package report

import (
	"testing"
	"time"

	. "github.com/ztrade/trademodel"
)

func TestReportEquityCurveDoesNotTreatMarginAsLoss(t *testing.T) {
	r := NewReportSimple()
	r.SetLever(1)
	r.OnBalanceInit(100000, 0)
	r.OnTrade(Trade{ID: "open", Action: OpenLong, Time: time.Unix(60, 0), Price: 83000, Amount: 1})
	r.OnTrade(Trade{ID: "close", Action: CloseLong, Time: time.Unix(120, 0), Price: 82000, Amount: 1})
	result, err := r.GetResult()
	if err != nil {
		t.Fatal(err)
	}
	if result.MaxDrawdown > 0.02 {
		t.Fatalf("margin was counted as a loss, max drawdown=%v", result.MaxDrawdown)
	}
	if result.MaxLose >= 0 {
		t.Fatalf("max single loss was not populated: %+v", result)
	}
	if result.EndBalance != 99000 {
		t.Fatalf("unexpected end balance: %v", result.EndBalance)
	}
}
