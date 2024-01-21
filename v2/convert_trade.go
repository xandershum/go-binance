package binance

import (
	"context"
	"net/http"
)

type ConvertTradeHistoryService struct {
	c         *Client
	startTime int64
	endTime   int64
	limit     *int32
}

// StartTime set startTime
func (s *ConvertTradeHistoryService) StartTime(startTime int64) *ConvertTradeHistoryService {
	s.startTime = startTime
	return s
}

// EndTime set endTime
func (s *ConvertTradeHistoryService) EndTime(endTime int64) *ConvertTradeHistoryService {
	s.endTime = endTime
	return s
}

// Limit set limit
func (s *ConvertTradeHistoryService) Limit(limit int32) *ConvertTradeHistoryService {
	s.limit = &limit
	return s
}

// Do send request
func (s *ConvertTradeHistoryService) Do(ctx context.Context, opts ...RequestOption) (*ConvertTradeHistory, error) {
	r := &request{
		method:   http.MethodGet,
		endpoint: "/sapi/v1/convert/tradeFlow",
		secType:  secTypeSigned,
	}
	r.setParam("startTime", s.startTime)
	r.setParam("endTime", s.endTime)
	if s.limit != nil {
		r.setParam("limit", *s.limit)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res := ConvertTradeHistory{}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// ConvertTradeHistory define the convert trade history
type ConvertTradeHistory struct {
	List      []ConvertTradeHistoryItem `json:"list"`
	StartTime int64                     `json:"startTime"`
	EndTime   int64                     `json:"endTime"`
	Limit     int32                     `json:"limit"`
	MoreData  bool                      `json:"moreData"`
}

// ConvertTradeHistoryItem define a convert trade history item
type ConvertTradeHistoryItem struct {
	QuoteId      string `json:"quoteId"`
	OrderId      int64  `json:"orderId"`
	OrderStatus  string `json:"orderStatus"`
	FromAsset    string `json:"fromAsset"`
	FromAmount   string `json:"fromAmount"`
	ToAsset      string `json:"toAsset"`
	ToAmount     string `json:"toAmount"`
	Ratio        string `json:"ratio"`
	InverseRatio string `json:"inverseRatio"`
	CreateTime   int64  `json:"createTime"`
}

type ConvertSendQuoteService struct {
	c          *Client
	fromAsset  string
	toAsset    string
	fromAmount *string
	toAmount   *string
	walletType *string
	validTime  *string
}

// FromAsset set fromAsset
func (s *ConvertSendQuoteService) FromAsset(fromAsset string) *ConvertSendQuoteService {
	s.fromAsset = fromAsset
	return s
}

// ToAsset set toAsset
func (s *ConvertSendQuoteService) ToAsset(toAsset string) *ConvertSendQuoteService {
	s.toAsset = toAsset
	return s
}

// FromAmount set fromAmount
func (s *ConvertSendQuoteService) FromAmount(fromAmount string) *ConvertSendQuoteService {
	s.fromAmount = &fromAmount
	return s
}

// ToAmount set toAmount
func (s *ConvertSendQuoteService) ToAmount(toAmount string) *ConvertSendQuoteService {
	s.toAmount = &toAmount
	return s
}

// WalletType set walletType
func (s *ConvertSendQuoteService) WalletType(walletType string) *ConvertSendQuoteService {
	s.walletType = &walletType
	return s
}

// ValidTime set validTime
func (s *ConvertSendQuoteService) ValidTime(validTime string) *ConvertSendQuoteService {
	s.validTime = &validTime
	return s
}

// Do send request
func (s *ConvertSendQuoteService) Do(ctx context.Context, opts ...RequestOption) (*ConvertQuote, error) {
	r := &request{
		method:   http.MethodPost,
		endpoint: "/sapi/v1/convert/getQuote",
		secType:  secTypeSigned,
	}

	m := params{
		"fromAsset": s.fromAsset,
		"toAsset":   s.toAsset,
	}
	if s.fromAmount != nil {
		m["fromAmount"] = *s.fromAmount
	}
	if s.toAmount != nil {
		m["toAmount"] = *s.toAmount
	}
	if s.walletType != nil {
		m["walletType"] = *s.walletType
	}
	if s.validTime != nil {
		m["validTime"] = *s.validTime
	}

	r.setParams(m)
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res := ConvertQuote{}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

type ConvertQuote struct {
	QuoteId        string `json:"quoteId"`
	Ratio          string `json:"ratio"`
	InverseRatio   string `json:"inverseRatio"`
	ValidTimestamp int64  `json:"validTimestamp"`
	ToAmount       string `json:"toAmount"`
	FromAmount     string `json:"fromAmount"`
}

type ConvertAcceptQuoteService struct {
	c       *Client
	quoteId string
}

// QuoteId set quoteId
func (s *ConvertAcceptQuoteService) QuoteId(quoteId string) *ConvertAcceptQuoteService {
	s.quoteId = quoteId
	return s
}

// Do send request
func (s *ConvertAcceptQuoteService) Do(ctx context.Context, opts ...RequestOption) (*ConvertOrder, error) {
	r := &request{
		method:   http.MethodPost,
		endpoint: "/sapi/v1/convert/acceptQuote",
		secType:  secTypeSigned,
	}

	r.setParam("quoteId", s.quoteId)

	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res := ConvertOrder{}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

type ConvertOrder struct {
	OrderId     string `json:"orderId"`
	CreateTime  int64  `json:"createTime"`
	OrderStatus string `json:"orderStatus"`
}

type ConvertOrderStatusService struct {
	c       *Client
	orderId string
	quoteId string
}

// OrderId set orderId
func (s *ConvertOrderStatusService) OrderId(orderId string) *ConvertOrderStatusService {
	s.orderId = orderId
	return s
}

// QuoteId set quoteId
func (s *ConvertOrderStatusService) QuoteId(quoteId string) *ConvertOrderStatusService {
	s.quoteId = quoteId
	return s
}

// Do send request
func (s *ConvertOrderStatusService) Do(ctx context.Context, opts ...RequestOption) (*ConvertOrderStatus, error) {
	r := &request{
		method:   http.MethodGet,
		endpoint: "/sapi/v1/convert/orderStatus",
		secType:  secTypeSigned,
	}

	if s.orderId != "" {
		r.setParam("orderId", s.orderId)
	}
	if s.quoteId != "" {
		r.setParam("quoteId", s.quoteId)
	}

	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return nil, err
	}
	res := ConvertOrderStatus{}
	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

type ConvertOrderStatus struct {
	OrderId      int64  `json:"orderId"`
	OrderStatus  string `json:"orderStatus"`
	FromAsset    string `json:"fromAsset"`
	FromAmount   string `json:"fromAmount"`
	ToAsset      string `json:"toAsset"`
	ToAmount     string `json:"toAmount"`
	Ratio        string `json:"ratio"`
	InverseRatio string `json:"inverseRatio"`
	CreateTime   int64  `json:"createTime"`
}
