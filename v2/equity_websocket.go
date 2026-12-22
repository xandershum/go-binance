package binance

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/adshao/go-binance/v2/common"
	"github.com/gorilla/websocket"
)

// 股票交易 WebSocket（wss://nbstream.binance.com/equity）。
// 与上游 wsServe 独立实现，避免修改上游 websocket.go 的函数签名。

const (
	EquityWsBaseURL = "wss://nbstream.binance.com/equity"

	EquityStreamPrice         = "price"
	EquityStreamCalendar      = "calendar"
	HkEquityStreamPrice       = "price@hk"
	HkEquityStreamMarketPhase = "market_phase@hk"
	HkEquityStreamTradability = "tradability@hk"
)

func EquityQuoteStream(symbol string) string {
	return wsStreamName(symbol, "@quote")
}

func EquityKlineStream(symbol, interval string) string {
	return wsStreamName(symbol, "@kline_"+interval)
}

func EquityTradingStatusStream(symbol string) string {
	return wsStreamName(symbol, "@tradingStatus")
}

func EquityTradabilityStream(symbol string) string {
	return wsStreamName(symbol, "@tradability")
}

func HkEquityQuoteStream(symbol string) string {
	return symbol + "@quote@hk"
}

func HkEquityKlineStream(symbol, interval string) string {
	return symbol + "@kline_" + interval + "@hk"
}

func HkEquityDepth10Stream(symbol string) string {
	return symbol + "@depth_10@hk"
}

// WsEquityServe 连接股票交易行情流并返回底层连接，便于后续动态 SUBSCRIBE / UNSUBSCRIBE。
// streams 为空时连接裸 /ws（RPC 模式），handler 收到原始消息；否则连接 /stream?streams=...，
// handler 收到拆包后的 data 内容。
func WsEquityServe(streams []string, handler WsHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	return wsServeStreams(EquityWsBaseURL, streams, handler, errHandler, nil)
}

// WsEquityServeWithProxy 同 WsEquityServe，可指定代理。
func WsEquityServeWithProxy(streams []string, handler WsHandler, errHandler ErrHandler, proxy *string) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	return wsServeStreams(EquityWsBaseURL, streams, handler, errHandler, proxy)
}

// WsHkEquityMarketServe 连接港股行情流：裸 /ws 连接 -> AUTHENTICATE -> SUBSCRIBE。
// 返回的连接可用于后续动态订阅（已认证，无需重复 AUTHENTICATE）。
func WsHkEquityMarketServe(token string, streams []string, handler WsHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	return wsHkEquityMarketServe(EquityWsBaseURL+"/ws", token, streams, handler, errHandler)
}

func wsHkEquityMarketServe(endpoint, token string, streams []string, handler WsHandler, errHandler ErrHandler) (*websocket.Conn, chan struct{}, chan struct{}, error) {
	c, _, err := newWsDialer(nil).Dial(endpoint, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	c.SetReadLimit(wsConnReadLimit)
	pending, err := hkEquityHandshake(c, token, streams)
	if err != nil {
		c.Close()
		return nil, nil, nil, err
	}
	return wsReadWithConn(c, false, handler, errHandler, pending)
}

// 鉴权和初始订阅确认之前，只有本函数读取连接。
func hkEquityHandshake(c *websocket.Conn, token string, streams []string) ([][]byte, error) {
	var pending [][]byte
	remaining := wsConnReadLimit
	requests := []wsRPCRequest{{Method: "AUTHENTICATE", Params: []string{token}, Id: 1}}
	if len(streams) > 0 {
		requests = append(requests, wsRPCRequest{Method: "SUBSCRIBE", Params: streams, Id: 2})
	}
	for _, req := range requests {
		deadline := time.Now().Add(WebsocketTimeoutReadWriteConnection)
		if err := c.SetReadDeadline(deadline); err != nil {
			return nil, err
		}
		if err := c.SetWriteDeadline(deadline); err != nil {
			return nil, err
		}
		if err := c.WriteJSON(req); err != nil {
			return nil, err
		}
		for {
			_, data, err := c.ReadMessage()
			if err != nil {
				return nil, err
			}
			var ack struct {
				common.APIError
				Error     *common.APIError `json:"error"`
				ID        int64            `json:"id"`
				Result    json.RawMessage  `json:"result"`
				Event     string           `json:"e"`
				EventTime int64            `json:"E"`
			}
			if err := json.Unmarshal(data, &ack); err != nil {
				return nil, err
			}
			if ack.Error != nil {
				return nil, ack.Error
			}
			if ack.Code != 0 {
				return nil, &ack.APIError
			}
			if ack.Event != "" {
				// 确认前到达的行情交给读协程按序分发，避免回调阻塞握手。
				remaining -= len(data)
				if remaining < 0 {
					return nil, websocket.ErrReadLimit
				}
				pending = append(pending, data)
				continue
			}
			if ack.ID != req.Id || len(ack.Result) == 0 || string(ack.Result) == "false" {
				return nil, fmt.Errorf("invalid %s acknowledgement", req.Method)
			}
			break
		}
	}
	if err := c.SetWriteDeadline(time.Time{}); err != nil {
		return nil, err
	}
	return pending, c.SetReadDeadline(time.Time{})
}

// WsEquityUserDataServe 订阅股票订单回报流。
// 美股使用 streamSuffix="@orderReport"；港股使用 "@orderReportV3"（三个市场共用，按 ac 过滤）。
func WsEquityUserDataServe(listenKey, streamSuffix string, handler WsHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	if streamSuffix == "" {
		streamSuffix = "@orderReport"
	}
	endpoint := EquityWsBaseURL + "/ws/" + listenKey + streamSuffix
	return wsServeWithConn(endpoint, false, handler, errHandler, nil)
}

// WsEquityOrderReportServe 美股订单回报流（{listenKey}@orderReport）。
func WsEquityOrderReportServe(listenKey string, handler WsHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	return WsEquityUserDataServe(listenKey, "@orderReport", handler, errHandler)
}

// WsHkEquityOrderReportServe 港股订单回报流（{listenKey}@orderReportV3）。
func WsHkEquityOrderReportServe(listenKey string, handler WsHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	return WsEquityUserDataServe(listenKey, "@orderReportV3", handler, errHandler)
}

// WsEquityHandler 按事件类型分发到回调，便于同时订阅多个行情流。
type WsEquityHandler struct {
	OnQuote         func(*EquityQuoteEvent)
	OnPrice         func(*EquityPriceEvent)
	OnKline         func(*EquityKlineEvent)
	OnCalendar      func(*EquityCalendarEvent)
	OnTradingStatus func(*EquityTradingStatusEvent)
	OnTradability   func(*EquityTradabilityEvent)
	OnOrderReport   func(*EquityOrderReportEvent)
	OnRaw           func([]byte)
	OnError         func(error)
}

// Dispatch 解析事件 e 字段并分发。
func (h *WsEquityHandler) Dispatch(message []byte) {
	var head map[string]json.RawMessage
	if err := json.Unmarshal(message, &head); err != nil {
		h.errorf(err)
		return
	}
	var eventType string
	if raw, ok := head["e"]; ok {
		if !h.unmarshal(raw, &eventType) {
			return
		}
	} else if h.OnError != nil {
		if _, ok := head["code"]; ok {
			var apiErr common.APIError
			if h.unmarshal(message, &apiErr) && apiErr.Code != 0 {
				h.OnError(&apiErr)
				return
			}
		}
		if raw, ok := head["error"]; ok && string(raw) != "null" {
			var apiErr common.APIError
			if h.unmarshal(raw, &apiErr) {
				h.OnError(&apiErr)
			}
			return
		}
	}
	switch eventType {
	case "quote":
		var ev EquityQuoteEvent
		if h.unmarshal(message, &ev) {
			if h.OnQuote != nil {
				h.OnQuote(&ev)
			}
		}
	case "price":
		var ev EquityPriceEvent
		if h.unmarshal(message, &ev) && h.OnPrice != nil {
			h.OnPrice(&ev)
		}
	case "kline":
		var ev EquityKlineEvent
		if h.unmarshal(message, &ev) && h.OnKline != nil {
			h.OnKline(&ev)
		}
	case "calendar":
		var ev EquityCalendarEvent
		if h.unmarshal(message, &ev) && h.OnCalendar != nil {
			h.OnCalendar(&ev)
		}
	case "tradingStatus":
		var ev EquityTradingStatusEvent
		if h.unmarshal(message, &ev) && h.OnTradingStatus != nil {
			h.OnTradingStatus(&ev)
		}
	case "tradability":
		var ev EquityTradabilityEvent
		if h.unmarshal(message, &ev) && h.OnTradability != nil {
			h.OnTradability(&ev)
		}
	case "orderReport", "orderReportV2", "orderReportV3":
		var ev EquityOrderReportEvent
		if h.unmarshal(message, &ev) && h.OnOrderReport != nil {
			h.OnOrderReport(&ev)
		}
	default:
		if h.OnRaw != nil {
			h.OnRaw(message)
		}
	}
}

func (h *WsEquityHandler) unmarshal(message []byte, v interface{}) bool {
	if err := json.Unmarshal(message, v); err != nil {
		h.errorf(err)
		return false
	}
	return true
}

func (h *WsEquityHandler) errorf(err error) {
	if h.OnError != nil {
		h.OnError(err)
	}
}
