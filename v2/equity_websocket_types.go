package binance

import "encoding/json"

// ---------- WebSocket 事件 ----------

type EquityQuoteEvent struct {
	Event     string `json:"e"`
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	BidPrice  string `json:"bp"`
	AskPrice  string `json:"ap"`
	BidQty    int64  `json:"bs"`
	AskQty    int64  `json:"as"`
	Time      *int64 `json:"T"`
}

type EquityPriceRate struct {
	Symbol       string  `json:"s"`
	AssetCode    string  `json:"ac"`
	Price        string  `json:"p"`
	Time         int64   `json:"t"`
	PrevClose    *string `json:"pc"`
	TradeClose   *string `json:"tc"`
	LastRthClose *string `json:"lrc"`
	PrevRthClose *string `json:"prc"`
	MarketPhase  string  `json:"mp"` // C/ON/PRE/O/POST
}

type EquityPriceEvent struct {
	Event string             `json:"e"`
	Rates []*EquityPriceRate `json:"rates"`
}

type EquityKlineEvent struct {
	Event     string       `json:"e"`
	EventTime int64        `json:"E"`
	Symbol    string       `json:"s"`
	Kline     *EquityKline `json:"k"`
}

type EquityKline struct {
	StartTime int64   `json:"t"`
	EndTime   int64   `json:"ct"`
	Symbol    string  `json:"s"`
	Interval  string  `json:"i"`
	Open      string  `json:"o"`
	Close     string  `json:"c"`
	High      string  `json:"h"`
	Low       string  `json:"l"`
	Volume    string  `json:"v"`
	TradeNum  *int64  `json:"n"`
	IsFinal   bool    `json:"x"`
	VWAP      *string `json:"vw"`
}

// EquityCalendarEvent 市场阶段切换。实测推送：{"e":"calendar","from":"PRE_MARKET","to":"MARKET_OPEN","ts":...}
type EquityCalendarEvent struct {
	Event string `json:"e"`
	From  string `json:"from"`
	To    string `json:"to"`
	Ts    int64  `json:"ts"`
}

// EquityTradingStatusEvent 交易状态切换。status: TRADING_HALTED/TRADING_PAUSED/SHORT_SALE_RESTRICTED/
// TRADING_RESUMED/QUOTATION_RESUMED/TRADING_SUSPENDED/UNAVAILABLE；msg 为原因码（如 MATERIAL_NEWS）；
// z 为 Tape（C=CTA, N=UTP）。
type EquityTradingStatusEvent struct {
	Event       string `json:"e"`
	Symbol      string `json:"symbol"`
	AssetCode   string `json:"assetCode"`
	Status      string `json:"status"`
	Msg         string `json:"msg"`
	Time        int64  `json:"time"`
	Tape        string `json:"z"`
	Tradability string `json:"tradability"`
}

type EquityTradabilityEvent struct {
	Event       string `json:"e"`
	Symbol      string `json:"symbol"`
	AssetCode   string `json:"assetCode"`
	Tradability string `json:"tradability"`
	Time        int64  `json:"t"`
}

// EquityOrderReportEvent 订单回报（推送字段为小写枚举）。
// @orderReport 仅美股且无 ac 字段；@orderReportV2 / @orderReportV3 为多市场共用，按 ac 过滤。
// x=ORDER_UPDATE 为在途更新，x=ORDER_TERMINAL 为终态（此后不再推送该订单）。
type EquityOrderReportEvent struct {
	Event         string       `json:"e"`
	EventTime     int64        `json:"E"`
	ReportType    string       `json:"x"`
	AssetClass    string       `json:"ac"`
	OrderID       string       `json:"i"`
	ClientOrderID string       `json:"ci"`
	AssetID       string       `json:"ai"`
	Symbol        string       `json:"b"` // 原样保留资产码或 ticker，关联订单用 OrderID。
	QuoteAsset    string       `json:"q"`
	Side          string       `json:"S"`
	OrderType     string       `json:"o"`
	Price         *json.Number `json:"p"`
	StopPrice     *json.Number `json:"sp"`
	Quantity      json.Number  `json:"Q"`
	Notional      *json.Number `json:"N"`
	FilledQty     json.Number  `json:"fq"`
	FilledQuote   json.Number  `json:"FN"`
	TotalCost     json.Number  `json:"tc"`
	FilledPercent json.Number  `json:"Z"`
	Session       string       `json:"n"`
	Status        string       `json:"s"`
	OddLot        *bool        `json:"ol"`
	TimeInForce   string       `json:"f"`
	Time          int64        `json:"T"`
	UpdateTime    int64        `json:"U"`
}
