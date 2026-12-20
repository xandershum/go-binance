package binance

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEquityPlaceOrderRequestAndSignature(t *testing.T) {
	var gotMethod, gotPath, gotQuery, gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotKey = r.Header.Get("X-MBX-APIKEY")
		w.Write([]byte(`{"status":"S","orderId":"o1","clientOrderId":"c1"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-secret")
	c.BaseURL = srv.URL
	res, err := c.NewEquityPlaceOrderService().
		Symbol("AAPL").Side(EquitySideBuy).OrderType(EquityOrderTypeLimit).
		Quantity("1").Price("180.50").TradingSession(EquitySessionRTH).
		TimeInForce(EquityTimeInForceDay).ClientOrderId("c1").
		Do(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.OrderID != "o1" {
		t.Fatalf("orderId = %q", res.OrderID)
	}
	if gotMethod != http.MethodPost || gotPath != "/sapi/v1/equity/order/place" {
		t.Fatalf("method=%s path=%s", gotMethod, gotPath)
	}
	if gotKey != "test-key" {
		t.Fatalf("api key = %q", gotKey)
	}
	// 签名应在 query 中，且与参数拼接后的 HMAC 一致
	q := gotQuery
	sigIdx := len(q) - len("&signature=") - 64
	if sigIdx <= 0 {
		t.Fatalf("unexpected query: %s", q)
	}
	raw := q[:sigIdx]
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write([]byte(raw))
	want := hex.EncodeToString(mac.Sum(nil))
	if q[sigIdx+len("&signature="):] != want {
		t.Fatalf("signature mismatch: query=%s", q)
	}
	for _, kv := range []string{"symbol=AAPL", "side=BUY", "orderType=LIMIT", "price=180.50", "tradingSession=RTH"} {
		if !contains(q, kv) {
			t.Fatalf("query missing %s: %s", kv, q)
		}
	}
}

func TestEquityQuoteEmptyBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := NewClient("k", "s")
	c.BaseURL = srv.URL
	res, err := c.NewEquityQuoteService().Symbol("NOPE").Do(context.Background())
	if err != nil || res != nil {
		t.Fatalf("got %v, %v", res, err)
	}
}

func TestHkEquityQuoteArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sapi/v1/equity-hk/market/quote" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"symbol":"00700","bidPrice":"400","askPrice":"401"}]`))
	}))
	defer srv.Close()
	c := NewClient("k", "s")
	c.BaseURL = srv.URL
	res, err := c.NewHkEquityQuoteService().Symbol("00700").Do(context.Background())
	if err != nil || len(res) != 1 || res[0].Symbol != "00700" {
		t.Fatalf("got %v, %v", res, err)
	}
}

func TestEquityCombinedMessageParse(t *testing.T) {
	data, err := parseCombinedMessage([]byte(`{"stream":"AAPL@quote","data":{"e":"quote","s":"AAPL"}}`))
	if err != nil || string(data) != `{"e":"quote","s":"AAPL"}` {
		t.Fatalf("got %q, %v", data, err)
	}
	data, err = parseCombinedMessage([]byte(`{"result":null,"id":1}`))
	if err != nil || data != nil {
		t.Fatalf("ack got %q, %v", data, err)
	}
}

func TestEquityStreamNames(t *testing.T) {
	if got := EquityQuoteStream("aapl"); got != "AAPL@quote" {
		t.Fatalf("got %s", got)
	}
	if got := HkEquityQuoteStream("00700"); got != "00700@quote@hk" {
		t.Fatalf("got %s", got)
	}
	if got := EquityKlineStream("NVDA", "5m"); got != "NVDA@kline_5m" {
		t.Fatalf("got %s", got)
	}
}

func TestWsEquityHandlerDispatch(t *testing.T) {
	var gotQuote *EquityQuoteEvent
	var gotOrder *EquityOrderReportEvent
	h := &WsEquityHandler{
		OnQuote:       func(e *EquityQuoteEvent) { gotQuote = e },
		OnOrderReport: func(e *EquityOrderReportEvent) { gotOrder = e },
	}
	h.Dispatch([]byte(`{"e":"quote","E":1,"s":"AAPL","bp":"182.50","ap":"182.55","bs":100,"as":200,"T":1}`))
	if gotQuote == nil || gotQuote.Symbol != "AAPL" || gotQuote.BidPrice != "182.50" {
		t.Fatalf("quote = %+v", gotQuote)
	}
	h.Dispatch([]byte(`{"e":"orderReport","ac":"hk_equity","b":"00700","i":"o1","s":"filled","ol":null}`))
	if gotOrder == nil || gotOrder.AssetClass != "hk_equity" || gotOrder.OrderID != "o1" || gotOrder.OddLot != nil {
		t.Fatalf("order = %+v", gotOrder)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
