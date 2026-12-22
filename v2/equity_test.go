package binance

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
		if r.URL.Path != "/sapi/v1/equity-hk/market/quote" || r.URL.Query().Get("symbol") != "00700,00941" || r.URL.Query().Has("symbols") {
			t.Errorf("request = %s", r.URL)
		}
		w.Write([]byte(`[{"symbol":"00700","bidPrice":"400","askPrice":"401","bidSize":1000,"askSize":500,"quoteTime":1790000000000}]`))
	}))
	defer srv.Close()
	c := NewClient("k", "s")
	c.BaseURL = srv.URL
	res, err := c.NewHkEquityQuoteService().Symbols([]string{"00700", "00941"}).Do(context.Background())
	if err != nil || len(res) != 1 || res[0].Symbol != "00700" || res[0].BidSize != 1000 || res[0].AskSize != 500 || res[0].QuoteTime != 1790000000000 {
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

func TestEquityUnsettledBalance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sapi/v1/equity/unsettled-balance" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"asset":"USDC","unsettledAmount":"4104.83","btcValuation":"0.04104830"}]`))
	}))
	defer srv.Close()
	c := NewClient("k", "s")
	c.BaseURL = srv.URL
	res, err := c.NewEquityUnsettledBalanceService().Do(context.Background())
	if err != nil || len(res) != 1 || res[0].Asset != "USDC" || res[0].UnsettledAmount != "4104.83" {
		t.Fatalf("got %v, %v", res, err)
	}
}

func TestEquityExchangeInfoFields(t *testing.T) {
	var info EquityExchangeInfo
	raw := `{"timezone":"UTC","symbols":[{"symbol":"AAPL","tradability":"BUY_SELL","tradabilityUpdateTime":1,"overnightSupported":true,"fractionable":true,"fractionableEh":true,"extendedSession":true,"maxNumOrders":200,"stepSize":"0.000000001","multiplierUp":"1.1000","multiplierDown":"0.9000","maxQty":"1000000","minQty":"0.001","minNotional":"5","maxNotional":"1000000","listingTime":2,"delistingTime":3}]}`
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		t.Fatal(err)
	}
	s := info.Symbols[0]
	if s.Tradability != "BUY_SELL" || !s.OvernightSupported || !s.Fractionable || !s.ExtendedSession ||
		s.MaxNumOrders != 200 || s.StepSize != "0.000000001" || s.MinNotional != "5" || s.ListingTime != 2 || s.DelistingTime == nil || *s.DelistingTime != 3 {
		t.Fatalf("symbol = %+v", s)
	}
	var assets []*EquityTokenizedAsset
	raw = `[{"assetCode":"AAPLB","assetName":"Apple (bStocks)","underlyingEquitySymbol":"AAPL","multiplier":"1","multiplierValid":true,"convertEligible":true,"convertEnabled":true}]`
	if err := json.Unmarshal([]byte(raw), &assets); err != nil {
		t.Fatal(err)
	}
	if assets[0].AssetCode != "AAPLB" || assets[0].UnderlyingEquitySymbol != "AAPL" || assets[0].ConvertEnabled == nil || !*assets[0].ConvertEnabled {
		t.Fatalf("asset = %+v", assets[0])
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
	h.Dispatch([]byte(`{"e":"orderReport","ac":"hk_equity","b":"00700","i":"o1","s":"filled","ol":null,"x":"ORDER_TERMINAL","T":10,"U":11}`))
	if gotOrder == nil || gotOrder.AssetClass != "hk_equity" || gotOrder.OrderID != "o1" || gotOrder.OddLot != nil ||
		gotOrder.ReportType != "ORDER_TERMINAL" || gotOrder.UpdateTime != 11 || gotOrder.Time != 10 {
		t.Fatalf("order = %+v", gotOrder)
	}
	gotOrder = nil
	h.Dispatch([]byte(`{"e":"orderReportV3","ac":"hk_equity","b":"00700","i":"o2","s":"new"}`))
	if gotOrder == nil || gotOrder.OrderID != "o2" {
		t.Fatalf("v3 order = %+v", gotOrder)
	}
	var gotCal *EquityCalendarEvent
	h.OnCalendar = func(e *EquityCalendarEvent) { gotCal = e }
	h.Dispatch([]byte(`{"e":"calendar","from":"PRE_MARKET","to":"MARKET_OPEN","ts":1797863403844}`))
	if gotCal == nil || gotCal.From != "PRE_MARKET" || gotCal.To != "MARKET_OPEN" || gotCal.Ts != 1797863403844 {
		t.Fatalf("calendar = %+v", gotCal)
	}
	var gotTrad *EquityTradabilityEvent
	h.OnTradability = func(e *EquityTradabilityEvent) { gotTrad = e }
	h.Dispatch([]byte(`{"e":"tradability","symbol":"AAPL","assetCode":"EQ_AAPL","tradability":"BUY_SELL","t":1712345678000}`))
	if gotTrad == nil || gotTrad.Symbol != "AAPL" || gotTrad.AssetCode != "EQ_AAPL" || gotTrad.Tradability != "BUY_SELL" || gotTrad.Time != 1712345678000 {
		t.Fatalf("tradability = %+v", gotTrad)
	}
	var gotTS *EquityTradingStatusEvent
	h.OnTradingStatus = func(e *EquityTradingStatusEvent) { gotTS = e }
	h.Dispatch([]byte(`{"e":"tradingStatus","symbol":"AAPL","assetCode":"EQ_AAPL","status":"TRADING_HALTED","msg":"MATERIAL_NEWS","time":1614021300000,"z":"C","tradability":"NONE"}`))
	if gotTS == nil || gotTS.Symbol != "AAPL" || gotTS.AssetCode != "EQ_AAPL" || gotTS.Status != "TRADING_HALTED" ||
		gotTS.Msg != "MATERIAL_NEWS" || gotTS.Time != 1614021300000 || gotTS.Tape != "C" || gotTS.Tradability != "NONE" {
		t.Fatalf("tradingStatus = %+v", gotTS)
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
