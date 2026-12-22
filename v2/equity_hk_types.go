package binance

type HkEquityExchangeInfo struct {
	Timezone string            `json:"timezone"`
	Symbols  []*HkEquitySymbol `json:"symbols"`
}

type HkEquitySymbol struct {
	Symbol         string   `json:"symbol"`
	Currency       string   `json:"currency"`
	SecurityType   string   `json:"securityType"`
	Tradability    string   `json:"tradability"`
	Status         string   `json:"status"`
	Delisted       bool     `json:"delisted"`
	LotSize        string   `json:"lotSize"`
	TickSize       string   `json:"tickSize"`
	MinQty         string   `json:"minQty"`
	MaxQty         string   `json:"maxQty"`
	MinNotional    string   `json:"minNotional"`
	MaxNotional    string   `json:"maxNotional"`
	MultiplierUp   string   `json:"multiplierUp"`
	MultiplierDown string   `json:"multiplierDown"`
	MaxNumOrders   int      `json:"maxNumOrders"`
	Capabilities   []string `json:"capabilities"`
}

type HkEquityFxRate struct {
	Currency   string `json:"currency"`
	QuoteAsset string `json:"quoteAsset"`
	FxRate     string `json:"fxRate"`
}

type HkEquityOrderPreview struct {
	Currency                  string                   `json:"currency"`
	Turnover                  string                   `json:"turnover"`
	Commission                string                   `json:"commission"`
	TradingCommissionFiat     string                   `json:"tradingCommissionFiat"`
	PlatformFeeFiat           string                   `json:"platformFeeFiat"`
	SpreadFiat                string                   `json:"spreadFiat"`
	StatutoryFee              string                   `json:"statutoryFee"`
	StatutoryFeeAuthoritative bool                     `json:"statutoryFeeAuthoritative"`
	TotalFeeFiat              string                   `json:"totalFeeFiat"`
	TotalCost                 string                   `json:"totalCost"`
	NetReceiveFiat            *string                  `json:"netReceiveFiat"`
	QuoteAsset                string                   `json:"quoteAsset"`
	CommissionQuote           string                   `json:"commissionQuote"`
	TradingCommissionQuote    string                   `json:"tradingCommissionQuote"`
	PlatformFeeQuote          string                   `json:"platformFeeQuote"`
	SpreadQuote               string                   `json:"spreadQuote"`
	TotalFeeQuote             string                   `json:"totalFeeQuote"`
	RequiredPaymentQuote      string                   `json:"requiredPaymentQuote"`
	NetReceiveQuote           *string                  `json:"netReceiveQuote"`
	FxRate                    string                   `json:"fxRate"`
	FeeItems                  []*HkEquityFeeItem       `json:"feeItems"`
	Tokenize                  *HkEquityTokenizePreview `json:"tokenize"`
}

type HkEquityFeeItem struct {
	Type     string `json:"type"`
	TypeDesc string `json:"typeDesc"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type HkEquityTokenizePreview struct {
	Eligible       bool    `json:"eligible"`
	TokenizedAsset string  `json:"tokenizedAsset"`
	FeeRate        string  `json:"feeRate"`
	Fee            string  `json:"fee"`
	TotalDebited   string  `json:"totalDebited"`
	NetAmount      *string `json:"netAmount"`
}

type HkEquityMaxQuantityResponse struct {
	Symbol     string `json:"symbol"`
	QuoteAsset string `json:"quoteAsset"`
	OrderType  string `json:"orderType"`
	Price      string `json:"price"`
	Balance    string `json:"balance"`
	Quantity   string `json:"quantity"`
	LotSize    string `json:"lotSize"`
}

type HkEquityCancelAllResponse struct {
	Success      bool `json:"success"`
	Total        int  `json:"total"`
	SuccessCount int  `json:"successCount"`
	FailedCount  int  `json:"failedCount"`
}

type HkEquityOpenOrder struct {
	OrderID        string  `json:"orderId"`
	ClientOrderID  string  `json:"clientOrderId"`
	Symbol         string  `json:"symbol"`
	QuoteAsset     string  `json:"quoteAsset"`
	Side           string  `json:"side"`
	OrderType      string  `json:"orderType"`
	LimitPrice     *string `json:"limitPrice"`
	Qty            string  `json:"qty"`
	FilledQty      string  `json:"filledQty"`
	FilledNotional string  `json:"filledNotional"`
	TotalCost      string  `json:"totalCost"`
	FilledPercent  string  `json:"filledPercent"`
	Status         string  `json:"status"`
	Session        *string `json:"session"`
	CreatedAt      int64   `json:"createdAt"`
	UpdatedAt      int64   `json:"updatedAt"`
}

type HkEquityOrder struct {
	OrderID          string  `json:"orderId"`
	ClientOrderID    string  `json:"clientOrderId"`
	Symbol           string  `json:"symbol"`
	Quote            string  `json:"quote"`
	Side             string  `json:"side"`
	OrderType        string  `json:"orderType"`
	StopPrice        *string `json:"stopPrice"`
	Triggered        *bool   `json:"triggered"`
	Qty              string  `json:"qty"`
	FilledQty        string  `json:"filledQty"`
	TotalAmount      string  `json:"totalAmount"`
	TotalAmountQuote string  `json:"totalAmountQuote"`
	Fee              string  `json:"fee"`
	FeeQuote         string  `json:"feeQuote"`
	Session          *string `json:"session"`
	Status           string  `json:"status"`
	IsOddLot         bool    `json:"isOddLot"`
	Tokenize         bool    `json:"tokenize"`
	Source           string  `json:"source"`
	Cancelable       bool    `json:"cancelable"`
	CreatedAt        int64   `json:"createdAt"`
	UpdatedAt        int64   `json:"updatedAt"`
}

type HkEquityOrderHistoryRecord struct {
	HkEquityOrder
	Price *string `json:"price"`
}

type HkEquityOrderDetail struct {
	HkEquityOrder
	SymbolName     string                `json:"symbolName"`
	LimitPrice     *string               `json:"limitPrice"`
	FilledAvgPrice *string               `json:"filledAvgPrice"`
	FilledPercent  string                `json:"filledPercent"`
	TimeInForce    string                `json:"timeInForce"`
	TradeValue     string                `json:"tradeValue"`
	Commission     string                `json:"commission"`
	PlatformFee    string                `json:"platformFee"`
	FillFxRate     string                `json:"fillFxRate"`
	FilledAt       *int64                `json:"filledAt"`
	CanceledAt     *int64                `json:"canceledAt"`
	ExpiredAt      *int64                `json:"expiredAt"`
	SettlementDate *int64                `json:"settlementDate"`
	Trades         []*HkEquityOrderTrade `json:"trades"`
}

type HkEquityOrderTrade struct {
	EquityOrderTrade
	Fee        string `json:"fee"`
	FillFxRate string `json:"fillFxRate"`
}

type HkEquityTrade struct {
	HkEquityOrderTrade
	ClientOrderID  string `json:"clientOrderId"`
	OrderID        string `json:"orderId"`
	Symbol         string `json:"symbol"`
	Quote          string `json:"quote"`
	Side           string `json:"side"`
	OrderType      string `json:"orderType"`
	Total          string `json:"total"`
	UpdatedAt      int64  `json:"updatedAt"`
	SettlementDate int64  `json:"settlementDate"`
}

type HkEquityOrderHistoryResponse struct {
	Total int                           `json:"total"`
	Page  int                           `json:"page"`
	Size  int                           `json:"size"`
	Rows  []*HkEquityOrderHistoryRecord `json:"rows"`
}

type HkEquityTradeHistoryResponse struct {
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
	Rows  []*HkEquityTrade `json:"rows"`
}

type HkEquityTokenizedConvertResponse struct {
	TranID        int64   `json:"tranId"`
	ClientOrderID string  `json:"clientOrderId"`
	Status        string  `json:"status"`
	ExternalID    string  `json:"externalId"`
	Fee           string  `json:"fee"`
	NetAmount     *string `json:"netAmount"`
	TotalAmount   *string `json:"totalAmount"`
}

type HkEquityConvertStatus struct {
	TranID                int64   `json:"tranId"`
	ClientOrderID         string  `json:"clientOrderId"`
	UnderlyingSymbol      string  `json:"underlyingSymbol"`
	UnderlyingAssetAmount string  `json:"underlyingAssetAmount"`
	TokenizedAsset        string  `json:"tokenizedAsset"`
	TokenizedAssetAmount  string  `json:"tokenizedAssetAmount"`
	ConvertType           string  `json:"convertType"`
	Status                string  `json:"status"`
	Fee                   string  `json:"fee"`
	NetAmount             *string `json:"netAmount"`
	TotalAmount           *string `json:"totalAmount"`
}

type HkEquityTokenizedHistoryRecord struct {
	ID                    int64   `json:"id"`
	TranID                int64   `json:"tranId"`
	UnderlyingSymbol      string  `json:"underlyingSymbol"`
	UnderlyingAssetAmount string  `json:"underlyingAssetAmount"`
	TokenizedAsset        string  `json:"tokenizedAsset"`
	TokenizedAssetAmount  string  `json:"tokenizedAssetAmount"`
	ConvertType           string  `json:"convertType"`
	Status                string  `json:"status"`
	Fee                   string  `json:"fee"`
	NetAmount             *string `json:"netAmount"`
	ExternalID            string  `json:"externalId"`
	CreatedAt             int64   `json:"createdAt"`
	UpdatedAt             int64   `json:"updatedAt"`
}

type HkEquityTokenizedHistoryResponse struct {
	Rows       []*HkEquityTokenizedHistoryRecord `json:"rows"`
	HasMore    bool                              `json:"hasMore"`
	NextLastId *int64                            `json:"nextLastId"`
}

type HkEquityWssToken struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expiresIn"`
}
