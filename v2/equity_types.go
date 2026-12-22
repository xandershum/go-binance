package binance

// 本文件为币安股票交易（美股 / 港股）接口的公共类型定义。
// 仅新增文件，不修改上游 go-binance 任何源码。

// 股票交易通用枚举（请求与响应均为大写）。
const (
	EquitySideBuy  = "BUY"
	EquitySideSell = "SELL"

	EquityOrderTypeLimit           = "LIMIT"
	EquityOrderTypeMarket          = "MARKET"
	EquityOrderTypeStopLossLimit   = "STOP_LOSS_LIMIT"
	EquityOrderTypeTakeProfitLimit = "TAKE_PROFIT_LIMIT"

	EquityTimeInForceDay = "DAY"
	EquityTimeInForceGTC = "GTC"

	EquitySessionRTH      = "RTH"
	EquitySessionExtended = "EXTENDED"
	EquitySession24H      = "24H"
	EquitySessionHKAucCts = "HK_AUC_CTS"
	EquitySessionHKCts    = "HK_CTS"

	EquityWalletTypeCard = "CARD"
	EquityWalletTypeMain = "MAIN"

	EquityConvertTypeMint   = "MINT"
	EquityConvertTypeRedeem = "REDEEM"

	EquityAssetClassUSEquity = "us_equity"
	EquityAssetClassUSOption = "us_option"
	EquityAssetClassHKEquity = "hk_equity"
)

// ---------- 行情 ----------

type EquityExchangeInfo struct {
	Timezone string          `json:"timezone"`
	Symbols  []*EquitySymbol `json:"symbols"`
}

type EquitySymbol struct {
	Symbol                string `json:"symbol"`
	Tradability           string `json:"tradability"`
	TradabilityUpdateTime int64  `json:"tradabilityUpdateTime"`
	OvernightSupported    bool   `json:"overnightSupported"`
	Fractionable          bool   `json:"fractionable"`
	FractionableEh        bool   `json:"fractionableEh"`
	ExtendedSession       bool   `json:"extendedSession"`
	MaxNumOrders          int    `json:"maxNumOrders"`
	StepSize              string `json:"stepSize"`
	MultiplierUp          string `json:"multiplierUp"`
	MultiplierDown        string `json:"multiplierDown"`
	MaxQty                string `json:"maxQty"`
	MinQty                string `json:"minQty"`
	MinNotional           string `json:"minNotional"`
	MaxNotional           string `json:"maxNotional"`
	ListingTime           int64  `json:"listingTime"`
	DelistingTime         *int64 `json:"delistingTime"`
}

type EquityTokenizedAsset struct {
	AssetCode              string `json:"assetCode"`
	AssetName              string `json:"assetName"`
	UnderlyingEquitySymbol string `json:"underlyingEquitySymbol"`
	Multiplier             string `json:"multiplier"`
	MultiplierValid        *bool  `json:"multiplierValid"`
	ConvertEligible        *bool  `json:"convertEligible"`
	ConvertEnabled         *bool  `json:"convertEnabled"`
}

// EquityUnsettledBalance 未结算资产（/sapi/v1/equity/unsettled-balance，美股 + 港股按资产合并）。
type EquityUnsettledBalance struct {
	Asset           string `json:"asset"`
	UnsettledAmount string `json:"unsettledAmount"`
	BtcValuation    string `json:"btcValuation"`
}

type EquityQuote struct {
	Symbol    string `json:"symbol"`
	BidPrice  string `json:"bidPrice"`
	AskPrice  string `json:"askPrice"`
	BidSize   int64  `json:"bidSize"`
	AskSize   int64  `json:"askSize"`
	QuoteTime int64  `json:"quoteTime,omitempty"`
}

// ---------- 下单 / 撤单 ----------

type EquityOrderResponse struct {
	Status        string `json:"status"`
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
}

type EquityCancelResponse struct {
	Status  string `json:"status"`
	OrderID string `json:"orderId"`
}

type EquityCancelAllResponse struct {
	Success bool `json:"success"`
}

type EquityOrder struct {
	OrderID        string  `json:"orderId"`
	Symbol         string  `json:"symbol"`
	Quote          string  `json:"quote"`
	Side           string  `json:"side"`
	OrderType      string  `json:"orderType"`
	LimitPrice     *string `json:"limitPrice"`
	AvgFilledPrice *string `json:"avgFilledPrice"`
	Qty            *string `json:"qty"`
	Notional       *string `json:"notional"`
	FilledQty      string  `json:"filledQty"`
	FilledTotal    *string `json:"filledTotal"`
	Fee            *string `json:"fee"`
	Session        *string `json:"session"`
	Status         string  `json:"status"`
	CreatedAt      int64   `json:"createdAt"`
	UpdatedAt      int64   `json:"updatedAt"`
}

type EquityOrderDetail struct {
	EquityOrder
	ClientOrderID string              `json:"clientOrderId"`
	Trades        []*EquityOrderTrade `json:"trades"`
}

type EquityOrderTrade struct {
	ExecutionID string `json:"executionId"`
	ExecutionAt int64  `json:"executionAt"`
	Price       string `json:"price"`
	Qty         string `json:"qty"`
}

type EquityTrade struct {
	EquityOrderTrade
	OrderID   string `json:"orderId"`
	Symbol    string `json:"symbol"`
	Quote     string `json:"quote"`
	Side      string `json:"side"`
	OrderType string `json:"orderType"`
	Total     string `json:"total"`
	UpdatedAt int64  `json:"updatedAt"`
}

type EquityOrderHistoryResponse struct {
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	Rows  []*EquityOrder `json:"rows"`
}

type EquityTradeHistoryResponse struct {
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	Rows  []*EquityTrade `json:"rows"`
}

type EquityTokenizedConvertResponse struct {
	IssuerRequestID                string `json:"issuerRequestId"`
	Status                         string `json:"status"`
	TokenizedAssetSettleWalletType string `json:"tokenizedAssetSettleWalletType"`
}

type EquityTokenizedConvertStatus struct {
	EquityTokenizedConvertResponse
	UnderlyingAsset       string `json:"underlyingAsset"`
	UnderlyingAssetAmount string `json:"underlyingAssetAmount"`
	TokenizedAsset        string `json:"tokenizedAsset"`
	TokenizedAssetAmount  string `json:"tokenizedAssetAmount"`
	ConvertType           string `json:"convertType"`
	CreatedAt             int64  `json:"createdAt"`
	UpdatedAt             int64  `json:"updatedAt"`
}

type EquityTokenizedHistoryResponse struct {
	Rows       []*EquityTokenizedConvertStatus `json:"rows"`
	HasMore    bool                            `json:"hasMore"`
	NextLastId int64                           `json:"nextLastId"`
}

type EquityCorpActionRecord struct {
	ID           int64  `json:"id"`
	UserID       int64  `json:"userId"`
	AssetCode    string `json:"assetCode"`
	EventType    string `json:"eventType"`
	Amount       string `json:"amount"`
	DBModifyTime int64  `json:"dbModifyTime"`
}

type EquityCorpActionResponse struct {
	Items    []*EquityCorpActionRecord `json:"items"`
	NextTime *int64                    `json:"nextTime"`
	NextId   *int64                    `json:"nextId"`
}

type EquityListenKey struct {
	ListenKey string `json:"listenKey"`
}
