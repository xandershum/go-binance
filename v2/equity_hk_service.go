package binance

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// 港股股票交易 REST API（/sapi/v1/equity-hk/*）。

func (c *Client) NewHkEquityExchangeInfoService() *HkEquityExchangeInfoService {
	return &HkEquityExchangeInfoService{c: c}
}

type HkEquityExchangeInfoService struct {
	c      *Client
	symbol string
}

func (s *HkEquityExchangeInfoService) Symbol(v string) *HkEquityExchangeInfoService {
	s.symbol = v
	return s
}

func (s *HkEquityExchangeInfoService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityExchangeInfo, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/market/exchangeInfo", secType: secTypeAPIKey}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityExchangeInfo)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityTokenizedAssetsService() *HkEquityTokenizedAssetsService {
	return &HkEquityTokenizedAssetsService{c: c}
}

type HkEquityTokenizedAssetsService struct{ c *Client }

func (s *HkEquityTokenizedAssetsService) Do(ctx context.Context, opts ...RequestOption) (res []*EquityTokenizedAsset, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/market/tokenized-assets", secType: secTypeAPIKey}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityQuoteService() *HkEquityQuoteService {
	return &HkEquityQuoteService{c: c}
}

type HkEquityQuoteService struct {
	c      *Client
	symbol string
}

func (s *HkEquityQuoteService) Symbol(v string) *HkEquityQuoteService { s.symbol = v; return s }
func (s *HkEquityQuoteService) Symbols(v []string) *HkEquityQuoteService {
	s.symbol = strings.Join(v, ",")
	return s
}

// Do 响应恒为数组；未知 ticker 会被服务端拒绝。
func (s *HkEquityQuoteService) Do(ctx context.Context, opts ...RequestOption) (res []*EquityQuote, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/market/quote", secType: secTypeAPIKey}
	tickers := strings.Split(s.symbol, ",")
	if len(tickers) > 100 {
		return nil, &equityUsageError{"at most 100 HK symbols per quote request"}
	}
	for _, ticker := range tickers {
		if strings.TrimSpace(ticker) == "" {
			return nil, &equityUsageError{"empty HK quote symbol"}
		}
	}
	r.setParam("symbol", s.symbol)
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityFxRateService() *HkEquityFxRateService {
	return &HkEquityFxRateService{c: c}
}

type HkEquityFxRateService struct{ c *Client }

func (s *HkEquityFxRateService) Do(ctx context.Context, opts ...RequestOption) (res []*HkEquityFxRate, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/fx/rate", secType: secTypeAPIKey}
	r.setParam(timestampKey, currentTimestamp()-s.c.TimeOffset)
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

// HkEquityOrderService 同时用于下单（POST /order/place）与下单预览（GET /order/preview）。
type HkEquityOrderService struct {
	c              *Client
	preview        bool
	symbol         string
	side           string
	orderType      string
	quantity       string
	price          string
	stopPrice      string
	tradingSession string
	timeInForce    string
	walletType     string
	quoteAsset     string
	clientOrderId  string
	tokenize       *bool
}

func (c *Client) NewHkEquityPlaceOrderService() *HkEquityOrderService {
	return &HkEquityOrderService{c: c}
}

func (c *Client) NewHkEquityOrderPreviewService() *HkEquityOrderService {
	return &HkEquityOrderService{c: c, preview: true}
}

func (s *HkEquityOrderService) Symbol(v string) *HkEquityOrderService { s.symbol = v; return s }
func (s *HkEquityOrderService) Side(v string) *HkEquityOrderService   { s.side = v; return s }
func (s *HkEquityOrderService) OrderType(v string) *HkEquityOrderService {
	s.orderType = v
	return s
}
func (s *HkEquityOrderService) Quantity(v string) *HkEquityOrderService { s.quantity = v; return s }
func (s *HkEquityOrderService) Price(v string) *HkEquityOrderService    { s.price = v; return s }
func (s *HkEquityOrderService) StopPrice(v string) *HkEquityOrderService {
	s.stopPrice = v
	return s
}
func (s *HkEquityOrderService) TradingSession(v string) *HkEquityOrderService {
	s.tradingSession = v
	return s
}
func (s *HkEquityOrderService) TimeInForce(v string) *HkEquityOrderService {
	s.timeInForce = v
	return s
}
func (s *HkEquityOrderService) WalletType(v string) *HkEquityOrderService { s.walletType = v; return s }
func (s *HkEquityOrderService) QuoteAsset(v string) *HkEquityOrderService { s.quoteAsset = v; return s }
func (s *HkEquityOrderService) ClientOrderId(v string) *HkEquityOrderService {
	s.clientOrderId = v
	return s
}
func (s *HkEquityOrderService) Tokenize(v bool) *HkEquityOrderService { s.tokenize = &v; return s }

func (s *HkEquityOrderService) buildRequest() *request {
	method, endpoint := http.MethodPost, "/sapi/v1/equity-hk/order/place"
	if s.preview {
		method, endpoint = http.MethodGet, "/sapi/v1/equity-hk/order/preview"
	}
	r := &request{method: method, endpoint: endpoint, secType: secTypeSigned}
	r.setParam("symbol", s.symbol)
	r.setParam("side", s.side)
	r.setParam("orderType", s.orderType)
	if s.quantity != "" {
		r.setParam("quantity", s.quantity)
	}
	if s.price != "" {
		r.setParam("price", s.price)
	}
	if s.stopPrice != "" {
		r.setParam("stopPrice", s.stopPrice)
	}
	if !s.preview && s.tradingSession != "" {
		r.setParam("tradingSession", s.tradingSession)
	}
	if !s.preview && s.timeInForce != "" {
		r.setParam("timeInForce", s.timeInForce)
	}
	if !s.preview && s.walletType != "" {
		r.setParam("walletType", s.walletType)
	}
	if s.quoteAsset != "" {
		r.setParam("quoteAsset", s.quoteAsset)
	}
	if !s.preview && s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	if s.tokenize != nil {
		r.setParam("tokenize", strconv.FormatBool(*s.tokenize))
	}
	return r
}

// Do 下单返回 EquityOrderResponse；预览时返回 HkEquityOrderPreview（通过 DoPreview 方法获取）。
func (s *HkEquityOrderService) Do(ctx context.Context, opts ...RequestOption) (res *EquityOrderResponse, err error) {
	if s.preview {
		return nil, &equityUsageError{"use DoPreview for order preview"}
	}
	data, err := s.c.callAPI(ctx, s.buildRequest(), opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityOrderResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *HkEquityOrderService) DoPreview(ctx context.Context, opts ...RequestOption) (res *HkEquityOrderPreview, err error) {
	if !s.preview {
		return nil, &equityUsageError{"use Do for order placement"}
	}
	data, err := s.c.callAPI(ctx, s.buildRequest(), opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityOrderPreview)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

type equityUsageError struct{ msg string }

func (e *equityUsageError) Error() string { return e.msg }

func (c *Client) NewHkEquityMaxQuantityService() *HkEquityMaxQuantityService {
	return &HkEquityMaxQuantityService{c: c}
}

type HkEquityMaxQuantityService struct {
	quoteAsset string
	orderType  string
	c          *Client
	symbol     string
	price      string
	balance    string
}

func (s *HkEquityMaxQuantityService) Symbol(v string) *HkEquityMaxQuantityService {
	s.symbol = v
	return s
}
func (s *HkEquityMaxQuantityService) Price(v string) *HkEquityMaxQuantityService {
	s.price = v
	return s
}
func (s *HkEquityMaxQuantityService) Balance(v string) *HkEquityMaxQuantityService {
	s.balance = v
	return s
}

func (s *HkEquityMaxQuantityService) OrderType(v string) *HkEquityMaxQuantityService {
	s.orderType = v
	return s
}

func (s *HkEquityMaxQuantityService) QuoteAsset(v string) *HkEquityMaxQuantityService {
	s.quoteAsset = v
	return s
}

func (s *HkEquityMaxQuantityService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityMaxQuantityResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/order/max-quantity", secType: secTypeSigned}
	r.setParam("symbol", s.symbol)
	if s.orderType == "" {
		return nil, &equityUsageError{"orderType required"}
	}
	r.setParam("orderType", s.orderType)
	if s.quoteAsset != "" {
		r.setParam("quoteAsset", s.quoteAsset)
	}
	if s.price != "" {
		r.setParam("price", s.price)
	}
	if s.balance != "" {
		r.setParam("balance", s.balance)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityMaxQuantityResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityCancelOrderService() *HkEquityCancelOrderService {
	return &HkEquityCancelOrderService{c: c}
}

type HkEquityCancelOrderService struct {
	c       *Client
	orderId string
}

func (s *HkEquityCancelOrderService) OrderId(v string) *HkEquityCancelOrderService {
	s.orderId = v
	return s
}

func (s *HkEquityCancelOrderService) Do(ctx context.Context, opts ...RequestOption) (res *EquityCancelResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/order/cancel", secType: secTypeSigned}
	if s.orderId != "" {
		r.setParam("orderId", s.orderId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityCancelResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityCancelAllOrdersService() *HkEquityCancelAllOrdersService {
	return &HkEquityCancelAllOrdersService{c: c}
}

type HkEquityCancelAllOrdersService struct{ c *Client }

func (s *HkEquityCancelAllOrdersService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityCancelAllResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/order/cancel-all", secType: secTypeSigned}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityCancelAllResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityOpenOrdersService() *HkEquityOpenOrdersService {
	return &HkEquityOpenOrdersService{c: c}
}

type HkEquityOpenOrdersService struct {
	c *Client
}

func (s *HkEquityOpenOrdersService) Do(ctx context.Context, opts ...RequestOption) (res []*HkEquityOpenOrder, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/order/open-orders", secType: secTypeSigned}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityOrderHistoryService() *HkEquityOrderHistoryService {
	return &HkEquityOrderHistoryService{c: c}
}

type HkEquityOrderHistoryService struct {
	c         *Client
	symbol    string
	orderType string
	side      string
	status    string
	startTime int64
	endTime   int64
	size      int
	current   int
}

func (s *HkEquityOrderHistoryService) Symbol(v string) *HkEquityOrderHistoryService {
	s.symbol = v
	return s
}
func (s *HkEquityOrderHistoryService) OrderType(v string) *HkEquityOrderHistoryService {
	s.orderType = v
	return s
}
func (s *HkEquityOrderHistoryService) Side(v string) *HkEquityOrderHistoryService {
	s.side = v
	return s
}
func (s *HkEquityOrderHistoryService) Status(v string) *HkEquityOrderHistoryService {
	s.status = v
	return s
}
func (s *HkEquityOrderHistoryService) StartTime(v int64) *HkEquityOrderHistoryService {
	s.startTime = v
	return s
}
func (s *HkEquityOrderHistoryService) EndTime(v int64) *HkEquityOrderHistoryService {
	s.endTime = v
	return s
}
func (s *HkEquityOrderHistoryService) Limit(v int) *HkEquityOrderHistoryService { return s.Size(v) }
func (s *HkEquityOrderHistoryService) Size(v int) *HkEquityOrderHistoryService {
	s.size = v
	return s
}
func (s *HkEquityOrderHistoryService) Current(v int) *HkEquityOrderHistoryService {
	s.current = v
	return s
}

func (s *HkEquityOrderHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityOrderHistoryResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/order/history", secType: secTypeSigned}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	if s.orderType != "" {
		r.setParam("orderType", s.orderType)
	}
	if s.side != "" {
		r.setParam("side", s.side)
	}
	if s.status != "" {
		r.setParam("orderStatus", s.status)
	}
	if s.startTime > 0 {
		r.setParam("startTime", s.startTime)
	}
	if s.endTime > 0 {
		r.setParam("endTime", s.endTime)
	}
	if s.size > 0 {
		r.setParam("size", s.size)
	}
	if s.current > 0 {
		r.setParam("current", s.current)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityOrderHistoryResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityOrderDetailService() *HkEquityOrderDetailService {
	return &HkEquityOrderDetailService{c: c}
}

type HkEquityOrderDetailService struct {
	c             *Client
	orderId       string
	clientOrderId string
}

func (s *HkEquityOrderDetailService) OrderId(v string) *HkEquityOrderDetailService {
	s.orderId = v
	return s
}
func (s *HkEquityOrderDetailService) ClientOrderId(v string) *HkEquityOrderDetailService {
	s.clientOrderId = v
	return s
}

func (s *HkEquityOrderDetailService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityOrderDetail, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/order/detail", secType: secTypeSigned}
	if s.orderId != "" {
		r.setParam("orderId", s.orderId)
	}
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityOrderDetail)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityTradeHistoryService() *HkEquityTradeHistoryService {
	return &HkEquityTradeHistoryService{c: c}
}

type HkEquityTradeHistoryService struct {
	c         *Client
	symbol    string
	side      string
	orderId   string
	startTime int64
	endTime   int64
	size      int
	current   int
}

func (s *HkEquityTradeHistoryService) Symbol(v string) *HkEquityTradeHistoryService {
	s.symbol = v
	return s
}
func (s *HkEquityTradeHistoryService) Side(v string) *HkEquityTradeHistoryService {
	s.side = v
	return s
}
func (s *HkEquityTradeHistoryService) OrderId(v string) *HkEquityTradeHistoryService {
	s.orderId = v
	return s
}
func (s *HkEquityTradeHistoryService) StartTime(v int64) *HkEquityTradeHistoryService {
	s.startTime = v
	return s
}
func (s *HkEquityTradeHistoryService) EndTime(v int64) *HkEquityTradeHistoryService {
	s.endTime = v
	return s
}
func (s *HkEquityTradeHistoryService) Limit(v int) *HkEquityTradeHistoryService { return s.Size(v) }
func (s *HkEquityTradeHistoryService) Size(v int) *HkEquityTradeHistoryService {
	s.size = v
	return s
}
func (s *HkEquityTradeHistoryService) Current(v int) *HkEquityTradeHistoryService {
	s.current = v
	return s
}

func (s *HkEquityTradeHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityTradeHistoryResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/trade/history", secType: secTypeSigned}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	if s.side != "" {
		r.setParam("side", s.side)
	}
	if s.orderId != "" {
		r.setParam("orderId", s.orderId)
	}
	if s.startTime > 0 {
		r.setParam("startTime", s.startTime)
	}
	if s.endTime > 0 {
		r.setParam("endTime", s.endTime)
	}
	if s.size > 0 {
		r.setParam("size", s.size)
	}
	if s.current > 0 {
		r.setParam("current", s.current)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityTradeHistoryResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityTokenizedMintService() *HkEquityTokenizedMintService {
	return &HkEquityTokenizedMintService{c: c}
}

type HkEquityTokenizedMintService struct {
	c             *Client
	symbol        string
	quantity      string
	clientOrderId string
}

func (s *HkEquityTokenizedMintService) UnderlyingAsset(v string) *HkEquityTokenizedMintService {
	return s.Symbol(v)
}
func (s *HkEquityTokenizedMintService) Symbol(v string) *HkEquityTokenizedMintService {
	s.symbol = v
	return s
}
func (s *HkEquityTokenizedMintService) Quantity(v string) *HkEquityTokenizedMintService {
	s.quantity = v
	return s
}
func (s *HkEquityTokenizedMintService) ClientOrderId(v string) *HkEquityTokenizedMintService {
	s.clientOrderId = v
	return s
}

func (s *HkEquityTokenizedMintService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityTokenizedConvertResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/tokenized/mint", secType: secTypeSigned}
	r.setParam("underlyingAsset", s.symbol)
	r.setParam("underlyingAssetAmount", s.quantity)
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityTokenizedConvertResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityTokenizedRedeemService() *HkEquityTokenizedRedeemService {
	return &HkEquityTokenizedRedeemService{c: c}
}

type HkEquityTokenizedRedeemService struct {
	c              *Client
	tokenizedAsset string
	quantity       string
	clientOrderId  string
}

func (s *HkEquityTokenizedRedeemService) TokenizedAsset(v string) *HkEquityTokenizedRedeemService {
	s.tokenizedAsset = v
	return s
}
func (s *HkEquityTokenizedRedeemService) Quantity(v string) *HkEquityTokenizedRedeemService {
	s.quantity = v
	return s
}
func (s *HkEquityTokenizedRedeemService) ClientOrderId(v string) *HkEquityTokenizedRedeemService {
	s.clientOrderId = v
	return s
}

func (s *HkEquityTokenizedRedeemService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityTokenizedConvertResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/tokenized/redeem", secType: secTypeSigned}
	r.setParam("tokenizedAsset", s.tokenizedAsset)
	r.setParam("tokenizedAssetAmount", s.quantity)
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityTokenizedConvertResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityConvertStatusService() *HkEquityConvertStatusService {
	return &HkEquityConvertStatusService{c: c}
}

type HkEquityConvertStatusService struct {
	convertType   string
	c             *Client
	clientOrderId string
	tranId        string
}

func (s *HkEquityConvertStatusService) ClientOrderId(v string) *HkEquityConvertStatusService {
	s.clientOrderId = v
	return s
}
func (s *HkEquityConvertStatusService) TranId(v string) *HkEquityConvertStatusService {
	s.tranId = v
	return s
}

func (s *HkEquityConvertStatusService) ConvertType(v string) *HkEquityConvertStatusService {
	s.convertType = v
	return s
}

func (s *HkEquityConvertStatusService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityConvertStatus, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/tokenized/convert-status", secType: secTypeSigned}
	if s.convertType == "" || (s.clientOrderId == "") == (s.tranId == "") {
		return nil, &equityUsageError{"convertType and exactly one of clientOrderId or tranId required"}
	}
	r.setParam("convertType", s.convertType)
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	if s.tranId != "" {
		r.setParam("tranId", s.tranId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityConvertStatus)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityTokenizedHistoryService() *HkEquityTokenizedHistoryService {
	return &HkEquityTokenizedHistoryService{c: c}
}

type HkEquityTokenizedHistoryService struct {
	c         *Client
	symbol    string
	startTime int64
	endTime   int64
	limit     int
	lastId    string
}

func (s *HkEquityTokenizedHistoryService) Symbol(v string) *HkEquityTokenizedHistoryService {
	s.symbol = v
	return s
}
func (s *HkEquityTokenizedHistoryService) StartTime(v int64) *HkEquityTokenizedHistoryService {
	s.startTime = v
	return s
}
func (s *HkEquityTokenizedHistoryService) EndTime(v int64) *HkEquityTokenizedHistoryService {
	s.endTime = v
	return s
}
func (s *HkEquityTokenizedHistoryService) Limit(v int) *HkEquityTokenizedHistoryService {
	s.limit = v
	return s
}
func (s *HkEquityTokenizedHistoryService) FromId(v int64) *HkEquityTokenizedHistoryService {
	return s.LastId(strconv.FormatInt(v, 10))
}

// Deprecated: use FromId.
func (s *HkEquityTokenizedHistoryService) LastId(v string) *HkEquityTokenizedHistoryService {
	s.lastId = v
	return s
}

func (s *HkEquityTokenizedHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityTokenizedHistoryResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity-hk/tokenized/history", secType: secTypeSigned}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	if s.startTime > 0 {
		r.setParam("startTime", s.startTime)
	}
	if s.endTime > 0 {
		r.setParam("endTime", s.endTime)
	}
	if s.limit > 0 {
		r.setParam("limit", s.limit)
	}
	if s.lastId != "" {
		r.setParam("fromId", s.lastId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityTokenizedHistoryResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityDisclaimerService() *HkEquityDisclaimerService {
	return &HkEquityDisclaimerService{c: c}
}

type HkEquityDisclaimerService struct{ c *Client }

func (s *HkEquityDisclaimerService) Do(ctx context.Context, opts ...RequestOption) (err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/account/disclaimer", secType: secTypeSigned}
	return equityDisclaimerResult(s.c.callAPI(ctx, r, opts...))
}

func (c *Client) NewHkEquityListenKeyService() *HkEquityListenKeyService {
	return &HkEquityListenKeyService{c: c}
}

type HkEquityListenKeyService struct{ c *Client }

func (s *HkEquityListenKeyService) Do(ctx context.Context, opts ...RequestOption) (res *EquityListenKey, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/listenKey", secType: secTypeAPIKey}
	r.setParam(timestampKey, currentTimestamp()-s.c.TimeOffset)
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityListenKey)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewHkEquityWssTokenService() *HkEquityWssTokenService {
	return &HkEquityWssTokenService{c: c}
}

type HkEquityWssTokenService struct{ c *Client }

func (s *HkEquityWssTokenService) Do(ctx context.Context, opts ...RequestOption) (res *HkEquityWssToken, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity-hk/wss-token", secType: secTypeAPIKey}
	r.setParam(timestampKey, currentTimestamp()-s.c.TimeOffset)
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(HkEquityWssToken)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}
