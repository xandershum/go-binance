package binance

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Check the actual query sent by Do, including the absence of obsolete parameters.
func equityTestClient(t *testing.T, path, query, body string) *Client {
	t.Helper()
	c := NewClient("k", "s")
	c.do = func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "/sapi/v1/"+path, r.URL.Path)
		require.Equal(t, "k", r.Header.Get("X-MBX-APIKEY"))
		q := r.URL.Query()
		if !strings.Contains(path, "/market/") {
			require.NotEmpty(t, q.Get("timestamp"))
			if strings.HasSuffix(path, "/fx/rate") || strings.HasSuffix(path, "/listenKey") || strings.HasSuffix(path, "/wss-token") {
				require.False(t, q.Has("signature"))
			} else {
				require.NotEmpty(t, q.Get("signature"))
			}
		}
		q.Del("signature")
		q.Del("timestamp")
		require.Equal(t, query, q.Encode())
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	return c
}

func TestEquityMarketData(t *testing.T) {
	ctx := context.Background()
	c := equityTestClient(t, "equity-hk/market/exchangeInfo", "symbol=00700", `{"timezone":"Asia/Hong_Kong","symbols":[{"symbol":"00700","currency":"HKD","securityType":"STOCK","status":"TRADING","delisted":false,"lotSize":"100","tickSize":"0.200","capabilities":["TRADE","TOKENIZE"]}]}`)
	info, err := c.NewHkEquityExchangeInfoService().Symbol("00700").Do(ctx)
	require.NoError(t, err)
	require.Len(t, info.Symbols, 1)
	symbol := info.Symbols[0]
	require.Equal(t, "100", symbol.LotSize)
	require.Equal(t, "0.200", symbol.TickSize)
	require.Equal(t, "HKD", symbol.Currency)
	require.Equal(t, []string{"TRADE", "TOKENIZE"}, symbol.Capabilities)

	c = equityTestClient(t, "equity/market/quote", "symbol=AAPL", `{"symbol":"AAPL","bidPrice":"180.50","askPrice":"180.52","bidSize":100,"askSize":200}`)
	quote, err := c.NewEquityQuoteService().Symbol("AAPL").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(100), quote.BidSize)
	require.Equal(t, int64(200), quote.AskSize)

	c = equityTestClient(t, "equity-hk/fx/rate", "", `[{"currency":"HKD","quoteAsset":"USDC","fxRate":"7.72682"}]`)
	rates, err := c.NewHkEquityFxRateService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "HKD", rates[0].Currency)

	c = equityTestClient(t, "equity-hk/market/tokenized-assets", "", `[{"multiplierValid":null,"convertEnabled":false}]`)
	assets, err := c.NewHkEquityTokenizedAssetsService().Do(ctx)
	require.NoError(t, err)
	require.Nil(t, assets[0].MultiplierValid)
	require.NotNil(t, assets[0].ConvertEnabled)
	require.False(t, *assets[0].ConvertEnabled)
	for _, invalid := range []string{"", "00700,", strings.Repeat("00700,", 100) + "00941"} {
		_, err := c.NewHkEquityQuoteService().Symbol(invalid).Do(ctx)
		require.Error(t, err)
	}
}

func TestEquityOrderAndTradeHistory(t *testing.T) {
	ctx := context.Background()
	const orderQuery = "current=2&endTime=200&orderStatus=FILLED%2CCANCELED&size=10&startTime=100"
	const tradeQuery = "current=2&endTime=200&size=10&startTime=100"
	c := equityTestClient(t, "equity/order/history", orderQuery, `{"page":2,"size":10,"total":11,"rows":[{"qty":"1.50","filledQty":"1.50","notional":null,"quote":"USDC","createdAt":101,"updatedAt":123}]}`)
	orders, err := c.NewEquityOrderHistoryService().Current(2).Size(10).Status("FILLED,CANCELED").StartTime(100).EndTime(200).Do(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, orders.Page)
	require.Equal(t, 10, orders.Size)
	require.Equal(t, "1.50", *orders.Rows[0].Qty)
	require.Nil(t, orders.Rows[0].Notional)
	require.Equal(t, "1.50", orders.Rows[0].FilledQty)
	require.Equal(t, int64(123), orders.Rows[0].UpdatedAt)

	c = equityTestClient(t, "equity-hk/order/history", orderQuery, `{"page":2,"size":10,"rows":[{"price":"320.40","stopPrice":null,"triggered":null,"totalAmount":"32040","totalAmountQuote":"4104.83","feeQuote":"7.29","isOddLot":true}]}`)
	hk, err := c.NewHkEquityOrderHistoryService().Current(2).Limit(10).Status("FILLED,CANCELED").StartTime(100).EndTime(200).Do(ctx)
	require.NoError(t, err)
	require.True(t, hk.Rows[0].IsOddLot)
	require.Equal(t, "4104.83", hk.Rows[0].TotalAmountQuote)
	require.Nil(t, hk.Rows[0].Triggered)
	require.Equal(t, "320.40", *hk.Rows[0].Price)

	c = equityTestClient(t, "equity/trade/history", tradeQuery, `{"page":2,"size":10,"rows":[{"executionId":"exec","executionAt":101,"qty":"1","price":"185.01","total":"185.01"}]}`)
	trades, err := c.NewEquityTradeHistoryService().Current(2).Size(10).StartTime(100).EndTime(200).Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "exec", trades.Rows[0].ExecutionID)
	require.Equal(t, int64(101), trades.Rows[0].ExecutionAt)

	c = equityTestClient(t, "equity-hk/trade/history", tradeQuery, `{"page":2,"size":10,"rows":[{"fee":"10.20","fillFxRate":"7.82","settlementDate":123}]}`)
	hkTrades, err := c.NewHkEquityTradeHistoryService().Current(2).Size(10).StartTime(100).EndTime(200).Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "7.82", hkTrades.Rows[0].FillFxRate)
	require.Equal(t, "10.20", hkTrades.Rows[0].Fee)
}

func TestHkEquityOrders(t *testing.T) {
	ctx := context.Background()
	c := equityTestClient(t, "equity-hk/order/preview", "orderType=LIMIT&price=320.40&quantity=100&side=BUY&symbol=00700", `{"totalFeeQuote":"7.29","requiredPaymentQuote":"4104.83","feeItems":[{"type":"STAMP_DUTY","amount":"33.00"}],"tokenize":{"eligible":true,"netAmount":"99.9"}}`)
	preview, err := c.NewHkEquityOrderPreviewService().Symbol("00700").OrderType("LIMIT").Price("320.40").Quantity("100").Side("BUY").
		TradingSession("HK_CTS").TimeInForce("DAY").WalletType("MAIN").ClientOrderId("place-only").DoPreview(ctx)
	require.NoError(t, err)
	require.Equal(t, "7.29", preview.TotalFeeQuote)
	require.Equal(t, "33.00", preview.FeeItems[0].Amount)
	require.Equal(t, "99.9", *preview.Tokenize.NetAmount)

	c = equityTestClient(t, "equity-hk/order/max-quantity", "balance=10000&orderType=LIMIT&price=320.40&quoteAsset=USDC&symbol=00700", `{"orderType":"LIMIT","quoteAsset":"USDC","quantity":"200","lotSize":"100"}`)
	max, err := c.NewHkEquityMaxQuantityService().Symbol("00700").OrderType("LIMIT").QuoteAsset("USDC").Price("320.40").Balance("10000").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "200", max.Quantity)
	require.Equal(t, "USDC", max.QuoteAsset)

	c = equityTestClient(t, "equity-hk/order/cancel-all", "", `{"success":false,"total":3,"successCount":2,"failedCount":1}`)
	cancel, err := c.NewHkEquityCancelAllOrdersService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, cancel.SuccessCount)
	require.Equal(t, 1, cancel.FailedCount)

	c = equityTestClient(t, "equity-hk/order/detail", "orderId=o", `{"orderId":"o","filledAvgPrice":"123.45","trades":[{"executionId":"x","qty":"1","fee":"2.1","fillFxRate":"7.81"}]}`)
	detail, err := c.NewHkEquityOrderDetailService().OrderId("o").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "123.45", *detail.FilledAvgPrice)
	require.Equal(t, "x", detail.Trades[0].ExecutionID)
	require.Equal(t, "7.81", detail.Trades[0].FillFxRate)
}

func TestEquityTokenized(t *testing.T) {
	ctx := context.Background()
	c := equityTestClient(t, "equity/tokenized/mint", "underlyingAsset=AAPL&underlyingAssetAmount=1.5", `{"issuerRequestId":"u1","status":"P"}`)
	mint, err := c.NewEquityTokenizedMintService().UnderlyingAsset("AAPL").Quantity("1.5").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "u1", mint.IssuerRequestID)
	c = equityTestClient(t, "equity/tokenized/redeem", "tokenizedAsset=AAPLB&tokenizedAssetAmount=1.5", `{"issuerRequestId":"u2"}`)
	_, err = c.NewEquityTokenizedRedeemService().TokenizedAsset("AAPLB").Quantity("1.5").Do(ctx)
	require.NoError(t, err)
	c = equityTestClient(t, "equity-hk/tokenized/mint", "underlyingAsset=03968&underlyingAssetAmount=100", `{"tranId":1230000000001,"netAmount":"100","totalAmount":null}`)
	hk, err := c.NewHkEquityTokenizedMintService().UnderlyingAsset("03968").Quantity("100").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1230000000001), hk.TranID)
	require.Nil(t, hk.TotalAmount)

	c = equityTestClient(t, "equity-hk/tokenized/redeem", "tokenizedAsset=03968B&tokenizedAssetAmount=100", `{"fee":"0.1","netAmount":null,"totalAmount":"100.1"}`)
	redeem, err := c.NewHkEquityTokenizedRedeemService().TokenizedAsset("03968B").Quantity("100").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "100.1", *redeem.TotalAmount)
	require.Nil(t, redeem.NetAmount)

	c = equityTestClient(t, "equity-hk/tokenized/convert-status", "convertType=MINT&tranId=1230000000001", `{"status":"S","underlyingSymbol":"03968","tokenizedAssetAmount":"100"}`)
	status, err := c.NewHkEquityConvertStatusService().ConvertType("MINT").TranId("1230000000001").Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "03968", status.UnderlyingSymbol)
	_, err = c.NewHkEquityConvertStatusService().ConvertType("MINT").ClientOrderId("c").TranId("1").Do(ctx)
	require.Error(t, err)
}

func TestEquityCursors(t *testing.T) {
	ctx := context.Background()
	c := equityTestClient(t, "equity/tokenized/history", "lastId=10022&size=2", `{"nextLastId":10020,"hasMore":true,"rows":[{"issuerRequestId":"i","underlyingAssetAmount":"1.5"}]}`)
	us, err := c.NewEquityTokenizedHistoryService().LastId("10022").Size(2).Do(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(10020), us.NextLastId)
	require.Equal(t, "1.5", us.Rows[0].UnderlyingAssetAmount)
	c = equityTestClient(t, "equity-hk/tokenized/history", "fromId=7382910000000000002&limit=1", `{"nextLastId":7382910000000000001,"hasMore":true,"rows":[{"id":7382910000000000001,"tranId":123}]}`)
	hk, err := c.NewHkEquityTokenizedHistoryService().FromId(7382910000000000002).Limit(1).Do(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(7382910000000000001), *hk.NextLastId)
	require.Equal(t, *hk.NextLastId, hk.Rows[0].ID)
	require.True(t, hk.HasMore)
	c = equityTestClient(t, "equity-hk/tokenized/history", "fromId=7382910000000000001", `{"nextLastId":null,"hasMore":false,"rows":[]}`)
	hk, err = c.NewHkEquityTokenizedHistoryService().FromId(*hk.NextLastId).Do(ctx)
	require.NoError(t, err)
	require.Nil(t, hk.NextLastId)
	const body = `{"items":[{"id":9007199254740993,"assetCode":"EQ_AAPL","eventType":"DIVIDEND","dbModifyTime":123}],"nextId":9007199254740993,"nextTime":123}`
	c = equityTestClient(t, "equity/corp-action/history", "limit=20", body)
	corp, err := c.NewEquityCorpActionHistoryService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(9007199254740993), *corp.NextId)
	require.Equal(t, "EQ_AAPL", corp.Items[0].AssetCode)
	c = equityTestClient(t, "bstocks/corp-action/history", "limit=20", body)
	alias, err := c.NewBStocksCorpActionHistoryService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, corp, alias)
	_, err = c.NewEquityCorpActionHistoryService().LastTime(123).Do(ctx)
	require.Error(t, err)
	_, err = c.NewBStocksCorpActionHistoryService().LastId("1").Do(ctx)
	require.Error(t, err)
}

func TestEquityStreamKeysAndDisclaimer(t *testing.T) {
	ctx := context.Background()
	c := equityTestClient(t, "equity/listenKey", "", `{"listenKey":"us"}`)
	key, err := c.NewEquityListenKeyService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "us", key.ListenKey)

	c = equityTestClient(t, "equity-hk/listenKey", "", `{"listenKey":"hk"}`)
	key, err = c.NewHkEquityListenKeyService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, "hk", key.ListenKey)

	c = equityTestClient(t, "equity-hk/wss-token", "", `{"token":"jwt","expiresIn":3600}`)
	token, err := c.NewHkEquityWssTokenService().Do(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(3600), token.ExpiresIn)
	c = equityTestClient(t, "equity/account/disclaimer", "", `{"success":true}`)
	require.NoError(t, c.NewEquityDisclaimerService().Do(ctx))
	c = equityTestClient(t, "equity-hk/account/disclaimer", "", `{"success":false}`)
	require.Error(t, c.NewHkEquityDisclaimerService().Do(ctx))
}
