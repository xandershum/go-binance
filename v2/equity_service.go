package binance

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
)

// 美股股票交易 REST API（/sapi/v1/equity/*）。
// 本文件仅新增 Service 类型，不修改上游任何文件。

func (c *Client) NewEquityExchangeInfoService() *EquityExchangeInfoService {
	return &EquityExchangeInfoService{c: c}
}

type EquityExchangeInfoService struct {
	c      *Client
	symbol string
}

func (s *EquityExchangeInfoService) Symbol(symbol string) *EquityExchangeInfoService {
	s.symbol = symbol
	return s
}

func (s *EquityExchangeInfoService) Do(ctx context.Context, opts ...RequestOption) (res *EquityExchangeInfo, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/market/exchangeInfo", secType: secTypeAPIKey}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityExchangeInfo)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityTokenizedAssetsService() *EquityTokenizedAssetsService {
	return &EquityTokenizedAssetsService{c: c}
}

type EquityTokenizedAssetsService struct{ c *Client }

func (s *EquityTokenizedAssetsService) Do(ctx context.Context, opts ...RequestOption) (res []*EquityTokenizedAsset, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/market/tokenized-assets", secType: secTypeAPIKey}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityQuoteService() *EquityQuoteService {
	return &EquityQuoteService{c: c}
}

type EquityQuoteService struct {
	c      *Client
	symbol string
}

func (s *EquityQuoteService) Symbol(symbol string) *EquityQuoteService {
	s.symbol = symbol
	return s
}

// Do 返回 nil, nil 表示该 ticker 当前没有可用报价（文档约定返回空响应体）。
func (s *EquityQuoteService) Do(ctx context.Context, opts ...RequestOption) (res *EquityQuote, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/market/quote", secType: secTypeAPIKey}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	res = new(EquityQuote)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityPlaceOrderService() *EquityPlaceOrderService {
	return &EquityPlaceOrderService{c: c}
}

type EquityPlaceOrderService struct {
	c                              *Client
	symbol                         string
	side                           string
	orderType                      string
	quantity                       string
	price                          string
	notional                       string
	tradingSession                 string
	timeInForce                    string
	walletType                     string
	quoteAsset                     string
	clientOrderId                  string
	tokenize                       *bool
	tokenizedAssetSettleWalletType string
}

func (s *EquityPlaceOrderService) Symbol(v string) *EquityPlaceOrderService { s.symbol = v; return s }
func (s *EquityPlaceOrderService) Side(v string) *EquityPlaceOrderService   { s.side = v; return s }
func (s *EquityPlaceOrderService) OrderType(v string) *EquityPlaceOrderService {
	s.orderType = v
	return s
}
func (s *EquityPlaceOrderService) Quantity(v string) *EquityPlaceOrderService {
	s.quantity = v
	return s
}
func (s *EquityPlaceOrderService) Price(v string) *EquityPlaceOrderService { s.price = v; return s }
func (s *EquityPlaceOrderService) Notional(v string) *EquityPlaceOrderService {
	s.notional = v
	return s
}
func (s *EquityPlaceOrderService) TradingSession(v string) *EquityPlaceOrderService {
	s.tradingSession = v
	return s
}
func (s *EquityPlaceOrderService) TimeInForce(v string) *EquityPlaceOrderService {
	s.timeInForce = v
	return s
}
func (s *EquityPlaceOrderService) WalletType(v string) *EquityPlaceOrderService {
	s.walletType = v
	return s
}
func (s *EquityPlaceOrderService) QuoteAsset(v string) *EquityPlaceOrderService {
	s.quoteAsset = v
	return s
}
func (s *EquityPlaceOrderService) ClientOrderId(v string) *EquityPlaceOrderService {
	s.clientOrderId = v
	return s
}
func (s *EquityPlaceOrderService) Tokenize(v bool) *EquityPlaceOrderService {
	s.tokenize = &v
	return s
}
func (s *EquityPlaceOrderService) TokenizedAssetSettleWalletType(v string) *EquityPlaceOrderService {
	s.tokenizedAssetSettleWalletType = v
	return s
}

func (s *EquityPlaceOrderService) Do(ctx context.Context, opts ...RequestOption) (res *EquityOrderResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/order/place", secType: secTypeSigned}
	r.setParam("symbol", s.symbol)
	r.setParam("side", s.side)
	r.setParam("orderType", s.orderType)
	if s.quantity != "" {
		r.setParam("quantity", s.quantity)
	}
	if s.price != "" {
		r.setParam("price", s.price)
	}
	if s.notional != "" {
		r.setParam("notional", s.notional)
	}
	if s.tradingSession != "" {
		r.setParam("tradingSession", s.tradingSession)
	}
	if s.timeInForce != "" {
		r.setParam("timeInForce", s.timeInForce)
	}
	if s.walletType != "" {
		r.setParam("walletType", s.walletType)
	}
	if s.quoteAsset != "" {
		r.setParam("quoteAsset", s.quoteAsset)
	}
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	if s.tokenize != nil {
		r.setParam("tokenize", strconv.FormatBool(*s.tokenize))
	}
	if s.tokenizedAssetSettleWalletType != "" {
		r.setParam("tokenizedAssetSettleWalletType", s.tokenizedAssetSettleWalletType)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityOrderResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityCancelOrderService() *EquityCancelOrderService {
	return &EquityCancelOrderService{c: c}
}

type EquityCancelOrderService struct {
	c             *Client
	symbol        string
	orderId       string
	clientOrderId string
}

func (s *EquityCancelOrderService) Symbol(v string) *EquityCancelOrderService { s.symbol = v; return s }
func (s *EquityCancelOrderService) OrderId(v string) *EquityCancelOrderService {
	s.orderId = v
	return s
}
func (s *EquityCancelOrderService) ClientOrderId(v string) *EquityCancelOrderService {
	s.clientOrderId = v
	return s
}

func (s *EquityCancelOrderService) Do(ctx context.Context, opts ...RequestOption) (res *EquityCancelResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/order/cancel", secType: secTypeSigned}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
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
	res = new(EquityCancelResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityCancelAllOrdersService() *EquityCancelAllOrdersService {
	return &EquityCancelAllOrdersService{c: c}
}

type EquityCancelAllOrdersService struct{ c *Client }

func (s *EquityCancelAllOrdersService) Do(ctx context.Context, opts ...RequestOption) (res *EquityCancelAllResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/order/cancel-all", secType: secTypeSigned}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityCancelAllResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityOpenOrdersService() *EquityOpenOrdersService {
	return &EquityOpenOrdersService{c: c}
}

type EquityOpenOrdersService struct {
	c      *Client
	symbol string
}

func (s *EquityOpenOrdersService) Symbol(v string) *EquityOpenOrdersService { s.symbol = v; return s }

func (s *EquityOpenOrdersService) Do(ctx context.Context, opts ...RequestOption) (res []*EquityOrder, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/order/open-orders", secType: secTypeSigned}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityOrderHistoryService() *EquityOrderHistoryService {
	return &EquityOrderHistoryService{c: c}
}

type EquityOrderHistoryService struct {
	c         *Client
	symbol    string
	orderType string
	side      string
	status    string
	startTime int64
	endTime   int64
	limit     int
	lastId    string
}

func (s *EquityOrderHistoryService) Symbol(v string) *EquityOrderHistoryService {
	s.symbol = v
	return s
}
func (s *EquityOrderHistoryService) OrderType(v string) *EquityOrderHistoryService {
	s.orderType = v
	return s
}
func (s *EquityOrderHistoryService) Side(v string) *EquityOrderHistoryService { s.side = v; return s }
func (s *EquityOrderHistoryService) Status(v string) *EquityOrderHistoryService {
	s.status = v
	return s
}
func (s *EquityOrderHistoryService) StartTime(v int64) *EquityOrderHistoryService {
	s.startTime = v
	return s
}
func (s *EquityOrderHistoryService) EndTime(v int64) *EquityOrderHistoryService {
	s.endTime = v
	return s
}
func (s *EquityOrderHistoryService) Limit(v int) *EquityOrderHistoryService { s.limit = v; return s }
func (s *EquityOrderHistoryService) LastId(v string) *EquityOrderHistoryService {
	s.lastId = v
	return s
}

func (s *EquityOrderHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *EquityOrderHistoryResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/order/history", secType: secTypeSigned}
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
		r.setParam("status", s.status)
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
		r.setParam("lastId", s.lastId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityOrderHistoryResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityOrderDetailService() *EquityOrderDetailService {
	return &EquityOrderDetailService{c: c}
}

type EquityOrderDetailService struct {
	c             *Client
	symbol        string
	orderId       string
	clientOrderId string
}

func (s *EquityOrderDetailService) Symbol(v string) *EquityOrderDetailService { s.symbol = v; return s }
func (s *EquityOrderDetailService) OrderId(v string) *EquityOrderDetailService {
	s.orderId = v
	return s
}
func (s *EquityOrderDetailService) ClientOrderId(v string) *EquityOrderDetailService {
	s.clientOrderId = v
	return s
}

func (s *EquityOrderDetailService) Do(ctx context.Context, opts ...RequestOption) (res *EquityOrder, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/order/detail", secType: secTypeSigned}
	if s.symbol != "" {
		r.setParam("symbol", s.symbol)
	}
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
	res = new(EquityOrder)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityTradeHistoryService() *EquityTradeHistoryService {
	return &EquityTradeHistoryService{c: c}
}

type EquityTradeHistoryService struct {
	c         *Client
	symbol    string
	side      string
	orderId   string
	startTime int64
	endTime   int64
	limit     int
	lastId    string
}

func (s *EquityTradeHistoryService) Symbol(v string) *EquityTradeHistoryService {
	s.symbol = v
	return s
}
func (s *EquityTradeHistoryService) Side(v string) *EquityTradeHistoryService { s.side = v; return s }
func (s *EquityTradeHistoryService) OrderId(v string) *EquityTradeHistoryService {
	s.orderId = v
	return s
}
func (s *EquityTradeHistoryService) StartTime(v int64) *EquityTradeHistoryService {
	s.startTime = v
	return s
}
func (s *EquityTradeHistoryService) EndTime(v int64) *EquityTradeHistoryService {
	s.endTime = v
	return s
}
func (s *EquityTradeHistoryService) Limit(v int) *EquityTradeHistoryService { s.limit = v; return s }
func (s *EquityTradeHistoryService) LastId(v string) *EquityTradeHistoryService {
	s.lastId = v
	return s
}

func (s *EquityTradeHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *EquityTradeHistoryResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/trade/history", secType: secTypeSigned}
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
	if s.limit > 0 {
		r.setParam("limit", s.limit)
	}
	if s.lastId != "" {
		r.setParam("lastId", s.lastId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityTradeHistoryResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityTokenizedMintService() *EquityTokenizedMintService {
	return &EquityTokenizedMintService{c: c}
}

type EquityTokenizedMintService struct {
	c                              *Client
	underlyingAsset                string
	quantity                       string
	clientOrderId                  string
	tokenizedAssetSettleWalletType string
}

func (s *EquityTokenizedMintService) UnderlyingAsset(v string) *EquityTokenizedMintService {
	s.underlyingAsset = v
	return s
}
func (s *EquityTokenizedMintService) Quantity(v string) *EquityTokenizedMintService {
	s.quantity = v
	return s
}
func (s *EquityTokenizedMintService) ClientOrderId(v string) *EquityTokenizedMintService {
	s.clientOrderId = v
	return s
}
func (s *EquityTokenizedMintService) TokenizedAssetSettleWalletType(v string) *EquityTokenizedMintService {
	s.tokenizedAssetSettleWalletType = v
	return s
}

func (s *EquityTokenizedMintService) Do(ctx context.Context, opts ...RequestOption) (res *EquityTokenizedConvertResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/tokenized/mint", secType: secTypeSigned}
	r.setParam("underlyingAsset", s.underlyingAsset)
	r.setParam("quantity", s.quantity)
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	if s.tokenizedAssetSettleWalletType != "" {
		r.setParam("tokenizedAssetSettleWalletType", s.tokenizedAssetSettleWalletType)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityTokenizedConvertResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityTokenizedRedeemService() *EquityTokenizedRedeemService {
	return &EquityTokenizedRedeemService{c: c}
}

type EquityTokenizedRedeemService struct {
	c                              *Client
	tokenizedAsset                 string
	quantity                       string
	clientOrderId                  string
	tokenizedAssetSettleWalletType string
}

func (s *EquityTokenizedRedeemService) TokenizedAsset(v string) *EquityTokenizedRedeemService {
	s.tokenizedAsset = v
	return s
}
func (s *EquityTokenizedRedeemService) Quantity(v string) *EquityTokenizedRedeemService {
	s.quantity = v
	return s
}
func (s *EquityTokenizedRedeemService) ClientOrderId(v string) *EquityTokenizedRedeemService {
	s.clientOrderId = v
	return s
}
func (s *EquityTokenizedRedeemService) TokenizedAssetSettleWalletType(v string) *EquityTokenizedRedeemService {
	s.tokenizedAssetSettleWalletType = v
	return s
}

func (s *EquityTokenizedRedeemService) Do(ctx context.Context, opts ...RequestOption) (res *EquityTokenizedConvertResponse, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/tokenized/redeem", secType: secTypeSigned}
	r.setParam("tokenizedAsset", s.tokenizedAsset)
	r.setParam("quantity", s.quantity)
	if s.clientOrderId != "" {
		r.setParam("clientOrderId", s.clientOrderId)
	}
	if s.tokenizedAssetSettleWalletType != "" {
		r.setParam("tokenizedAssetSettleWalletType", s.tokenizedAssetSettleWalletType)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityTokenizedConvertResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityTokenizedConvertStatusService() *EquityTokenizedConvertStatusService {
	return &EquityTokenizedConvertStatusService{c: c}
}

type EquityTokenizedConvertStatusService struct {
	c               *Client
	issuerRequestId string
	convertType     string
}

func (s *EquityTokenizedConvertStatusService) IssuerRequestId(v string) *EquityTokenizedConvertStatusService {
	s.issuerRequestId = v
	return s
}
func (s *EquityTokenizedConvertStatusService) ConvertType(v string) *EquityTokenizedConvertStatusService {
	s.convertType = v
	return s
}

func (s *EquityTokenizedConvertStatusService) Do(ctx context.Context, opts ...RequestOption) (res *EquityTokenizedConvertResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/tokenized/convert-status", secType: secTypeSigned}
	if s.issuerRequestId != "" {
		r.setParam("issuerRequestId", s.issuerRequestId)
	}
	if s.convertType != "" {
		r.setParam("convertType", s.convertType)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityTokenizedConvertResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityTokenizedHistoryService() *EquityTokenizedHistoryService {
	return &EquityTokenizedHistoryService{c: c}
}

type EquityTokenizedHistoryService struct {
	c           *Client
	convertType string
	startTime   int64
	endTime     int64
	limit       int
	lastId      string
}

func (s *EquityTokenizedHistoryService) ConvertType(v string) *EquityTokenizedHistoryService {
	s.convertType = v
	return s
}
func (s *EquityTokenizedHistoryService) StartTime(v int64) *EquityTokenizedHistoryService {
	s.startTime = v
	return s
}
func (s *EquityTokenizedHistoryService) EndTime(v int64) *EquityTokenizedHistoryService {
	s.endTime = v
	return s
}
func (s *EquityTokenizedHistoryService) Limit(v int) *EquityTokenizedHistoryService {
	s.limit = v
	return s
}
func (s *EquityTokenizedHistoryService) LastId(v string) *EquityTokenizedHistoryService {
	s.lastId = v
	return s
}

func (s *EquityTokenizedHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *EquityTokenizedHistoryResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/tokenized/history", secType: secTypeSigned}
	if s.convertType != "" {
		r.setParam("convertType", s.convertType)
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
		r.setParam("lastId", s.lastId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityTokenizedHistoryResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityCorpActionHistoryService() *EquityCorpActionHistoryService {
	return &EquityCorpActionHistoryService{c: c}
}

type EquityCorpActionHistoryService struct {
	c        *Client
	limit    int
	lastTime int64
	lastId   string
}

func (s *EquityCorpActionHistoryService) Limit(v int) *EquityCorpActionHistoryService {
	s.limit = v
	return s
}
func (s *EquityCorpActionHistoryService) LastTime(v int64) *EquityCorpActionHistoryService {
	s.lastTime = v
	return s
}
func (s *EquityCorpActionHistoryService) LastId(v string) *EquityCorpActionHistoryService {
	s.lastId = v
	return s
}

func (s *EquityCorpActionHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *EquityCorpActionResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/equity/corp-action/history", secType: secTypeSigned}
	if s.limit > 0 {
		r.setParam("limit", s.limit)
	}
	if s.lastTime > 0 {
		r.setParam("lastTime", s.lastTime)
	}
	if s.lastId != "" {
		r.setParam("lastId", s.lastId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityCorpActionResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewBStocksCorpActionHistoryService() *BStocksCorpActionHistoryService {
	return &BStocksCorpActionHistoryService{c: c}
}

type BStocksCorpActionHistoryService struct {
	c        *Client
	limit    int
	lastTime int64
	lastId   string
}

func (s *BStocksCorpActionHistoryService) Limit(v int) *BStocksCorpActionHistoryService {
	s.limit = v
	return s
}
func (s *BStocksCorpActionHistoryService) LastTime(v int64) *BStocksCorpActionHistoryService {
	s.lastTime = v
	return s
}
func (s *BStocksCorpActionHistoryService) LastId(v string) *BStocksCorpActionHistoryService {
	s.lastId = v
	return s
}

func (s *BStocksCorpActionHistoryService) Do(ctx context.Context, opts ...RequestOption) (res *EquityCorpActionResponse, err error) {
	r := &request{method: http.MethodGet, endpoint: "/sapi/v1/bstocks/corp-action/history", secType: secTypeSigned}
	if s.limit > 0 {
		r.setParam("limit", s.limit)
	}
	if s.lastTime > 0 {
		r.setParam("lastTime", s.lastTime)
	}
	if s.lastId != "" {
		r.setParam("lastId", s.lastId)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res = new(EquityCorpActionResponse)
	if err = json.Unmarshal(data, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) NewEquityDisclaimerService() *EquityDisclaimerService {
	return &EquityDisclaimerService{c: c}
}

type EquityDisclaimerService struct{ c *Client }

func (s *EquityDisclaimerService) Do(ctx context.Context, opts ...RequestOption) (err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/account/disclaimer", secType: secTypeSigned}
	_, err = s.c.callAPI(ctx, r, opts...)
	return err
}

func (c *Client) NewEquityListenKeyService() *EquityListenKeyService {
	return &EquityListenKeyService{c: c}
}

type EquityListenKeyService struct{ c *Client }

func (s *EquityListenKeyService) Do(ctx context.Context, opts ...RequestOption) (res *EquityListenKey, err error) {
	r := &request{method: http.MethodPost, endpoint: "/sapi/v1/equity/listenKey", secType: secTypeSigned}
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
