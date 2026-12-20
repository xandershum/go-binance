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
	Timezone   string             `json:"timezone"`
	ServerTime int64              `json:"serverTime"`
	Symbols    []*EquitySymbol    `json:"symbols"`
	RateLimits []*EquityRateLimit `json:"rateLimits,omitempty"`
}

type EquityRateLimit struct {
	RateLimitType string `json:"rateLimitType"`
	Interval      string `json:"interval"`
	IntervalNum   int    `json:"intervalNum"`
	Limit         int    `json:"limit"`
}

type EquitySymbol struct {
	Symbol            string `json:"symbol"`
	Status            string `json:"status"`
	BaseAsset         string `json:"baseAsset"`
	QuoteAsset        string `json:"quoteAsset"`
	PricePrecision    int    `json:"pricePrecision"`
	QuantityPrecision int    `json:"quantityPrecision"`
	TickSize          string `json:"tickSize"`
	LotSize           string `json:"lotSize"`
	MinQty            string `json:"minQty"`
	MaxQty            string `json:"maxQty"`
	Tradability       string `json:"tradability"`
	TokenizedAsset    string `json:"tokenizedAsset"`
}

type EquityTokenizedAsset struct {
	UnderlyingAsset string `json:"underlyingAsset"`
	TokenizedAsset  string `json:"tokenizedAsset"`
	Multiplier      string `json:"multiplier"`
	ConvertEligible bool   `json:"convertEligible"`
	ConvertEnabled  bool   `json:"convertEnabled"`
	MultiplierValid bool   `json:"multiplierValid"`
}

type EquityQuote struct {
	Symbol    string `json:"symbol"`
	BidPrice  string `json:"bidPrice"`
	AskPrice  string `json:"askPrice"`
	BidQty    string `json:"bidQty"`
	AskQty    string `json:"askQty"`
	Time      int64  `json:"time"`
	EventTime int64  `json:"E"`
}

// ---------- 下单 / 撤单 ----------

type EquityOrderResponse struct {
	Status        string `json:"status"`
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	OrderType     string `json:"orderType"`
	Price         string `json:"price"`
	Quantity      string `json:"quantity"`
}

type EquityCancelResponse struct {
	Status        string `json:"status"`
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
	Symbol        string `json:"symbol"`
}

type EquityCancelAllResponse struct {
	Status        string `json:"status"`
	CanceledCount int    `json:"canceledCount"`
	FailedCount   int    `json:"failedCount"`
}

type EquityOrder struct {
	Symbol                         string         `json:"symbol"`
	OrderID                        string         `json:"orderId"`
	ClientOrderID                  string         `json:"clientOrderId"`
	Side                           string         `json:"side"`
	OrderType                      string         `json:"orderType"`
	Status                         string         `json:"status"`
	Price                          string         `json:"price"`
	StopPrice                      string         `json:"stopPrice"`
	LimitPrice                     string         `json:"limitPrice"`
	AvgFilledPrice                 string         `json:"avgFilledPrice"`
	Quantity                       string         `json:"quantity"`
	FilledQuantity                 string         `json:"filledQuantity"`
	Notional                       string         `json:"notional"`
	TimeInForce                    string         `json:"timeInForce"`
	Session                        string         `json:"session"`
	QuoteAsset                     string         `json:"quoteAsset"`
	Fee                            string         `json:"fee"`
	TokenizedAssetSettleWalletType string         `json:"tokenizedAssetSettleWalletType"`
	Time                           int64          `json:"time"`
	UpdateTime                     int64          `json:"updateTime"`
	TradeTime                      int64          `json:"tradeTime"`
	Trades                         []*EquityTrade `json:"trades,omitempty"`
}

type EquityTrade struct {
	Symbol         string `json:"symbol"`
	OrderID        string `json:"orderId"`
	ClientOrderID  string `json:"clientOrderId"`
	Side           string `json:"side"`
	Price          string `json:"price"`
	Quantity       string `json:"quantity"`
	QuoteQty       string `json:"quoteQty"`
	Fee            string `json:"fee"`
	Time           int64  `json:"time"`
	TradeID        string `json:"tradeId"`
	TokenizedAsset string `json:"tokenizedAsset"`
}

type EquityOrderHistoryResponse struct {
	Rows       []*EquityOrder `json:"rows"`
	Total      int            `json:"total"`
	NextLastId string         `json:"nextLastId"`
	NextTime   int64          `json:"nextTime"`
}

type EquityTradeHistoryResponse struct {
	Rows       []*EquityTrade `json:"rows"`
	Total      int            `json:"total"`
	NextLastId string         `json:"nextLastId"`
}

// ---------- 代币化 ----------

type EquityTokenizedConvertResponse struct {
	IssuerRequestID                string `json:"issuerRequestId"`
	Status                         string `json:"status"`
	ConvertType                    string `json:"convertType"`
	UnderlyingAsset                string `json:"underlyingAsset"`
	TokenizedAsset                 string `json:"tokenizedAsset"`
	Amount                         string `json:"amount"`
	TokenizedAssetSettleWalletType string `json:"tokenizedAssetSettleWalletType"`
	Time                           int64  `json:"time"`
	UpdateTime                     int64  `json:"updateTime"`
	ErrorMsg                       string `json:"errorMsg"`
}

type EquityTokenizedHistoryResponse struct {
	Rows       []*EquityTokenizedConvertResponse `json:"rows"`
	NextLastId string                            `json:"nextLastId"`
}

type EquityCorpActionRecord struct {
	Time   int64  `json:"time"`
	ID     string `json:"id"`
	Asset  string `json:"asset"`
	Type   string `json:"type"`
	Amount string `json:"amount"`
	Symbol string `json:"symbol"`
	Remark string `json:"remark"`
}

type EquityCorpActionResponse struct {
	Rows     []*EquityCorpActionRecord `json:"rows"`
	NextTime int64                     `json:"nextTime"`
	NextId   string                    `json:"nextId"`
}

// ---------- 港股汇率 ----------

type HkEquityFxRate struct {
	QuoteAsset string `json:"quoteAsset"`
	BaseAsset  string `json:"baseAsset"`
	FxRate     string `json:"fxRate"`
	Time       int64  `json:"time"`
}

// ---------- 用户数据流 ----------

type EquityListenKey struct {
	ListenKey string `json:"listenKey"`
}

type HkEquityWssToken struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expiresIn"`
}

// ---------- WebSocket 事件 ----------

type EquityQuoteEvent struct {
	Event     string `json:"e"`
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	BidPrice  string `json:"bp"`
	AskPrice  string `json:"ap"`
	BidQty    int64  `json:"bs"`
	AskQty    int64  `json:"as"`
	Time      int64  `json:"T"`
}

type EquityPriceRate struct {
	Symbol       string `json:"s"`
	Price        string `json:"p"`
	PrevClose    string `json:"pc"`
	TradeClose   string `json:"tc"`
	LastRthClose string `json:"lrc"`
	PrevRthClose string `json:"prc"`
}

type EquityPriceEvent struct {
	Event     string             `json:"e"`
	EventTime int64              `json:"E"`
	Rates     []*EquityPriceRate `json:"rates"`
}

type EquityKlineEvent struct {
	Event     string   `json:"e"`
	EventTime int64    `json:"E"`
	Symbol    string   `json:"s"`
	Kline     *WsKline `json:"k"`
}

type EquityCalendarEvent struct {
	Event     string `json:"e"`
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	Phase     string `json:"phase"`
	Status    string `json:"status"`
	Time      int64  `json:"time"`
}

type EquityTradingStatusEvent struct {
	Event     string `json:"e"`
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	Status    string `json:"status"`
	Reason    string `json:"reason"`
	Time      int64  `json:"time"`
}

type EquityTradabilityEvent struct {
	Event       string `json:"e"`
	EventTime   int64  `json:"E"`
	Symbol      string `json:"s"`
	Tradability string `json:"tradability"`
	Time        int64  `json:"time"`
}

// EquityOrderReportEvent 订单回报（推送字段为小写枚举；ac 为资产类别，务必按 ac 过滤）。
type EquityOrderReportEvent struct {
	Event         string `json:"e"`
	EventTime     int64  `json:"E"`
	AssetClass    string `json:"ac"`
	Symbol        string `json:"b"`
	OrderID       string `json:"i"`
	ClientOrderID string `json:"ci"`
	Side          string `json:"S"`
	OrderType     string `json:"o"`
	Status        string `json:"s"`
	Price         string `json:"p"`
	StopPrice     string `json:"sp"`
	Quantity      string `json:"q"`
	FilledQty     string `json:"fq"`
	FilledQuote   string `json:"fqv"`
	TimeInForce   string `json:"f"`
	Session       string `json:"tif,omitempty"`
	OddLot        *bool  `json:"ol"`
	QuoteAsset    string `json:"qa"`
	Time          int64  `json:"T"`
	UpdateTime    int64  `json:"E"`
}
