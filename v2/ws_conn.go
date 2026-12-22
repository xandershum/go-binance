package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/adshao/go-binance/v2/common"
	"github.com/gorilla/websocket"
)

// 兼容旧魔改分支中被其他项目使用的接口，全部以新增文件方式提供，不修改上游源码。

// WsCombinedPartialDepthServe100MsWithConn 与旧魔改版 WsCombinedPartialDepthServe100Ms 行为一致，
// 额外返回底层连接用于动态订阅/取消订阅。
func WsCombinedPartialDepthServe100MsWithConn(symbolLevels map[string]string, handler WsPartialDepthHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	endpoint := getCombinedEndpoint()
	for s, l := range symbolLevels {
		endpoint += fmt.Sprintf("%s@depth%s@100ms", strings.ToLower(s), l) + "/"
	}
	endpoint = endpoint[:len(endpoint)-1]
	cfg := newWsConfig(endpoint)

	rawHandler := func(message []byte) {
		var env struct {
			Stream string `json:"stream"`
			Data   struct {
				LastUpdateID int64      `json:"lastUpdateId"`
				Bids         [][]string `json:"bids"`
				Asks         [][]string `json:"asks"`
			} `json:"data"`
		}
		if err := json.Unmarshal(message, &env); err != nil {
			errHandler(err)
			return
		}
		if env.Stream == "" {
			return
		}
		event := new(WsPartialDepthEvent)
		event.Symbol = strings.ToUpper(strings.Split(env.Stream, "@")[0])
		event.LastUpdateID = env.Data.LastUpdateID
		for _, item := range env.Data.Bids {
			if len(item) >= 2 {
				event.Bids = append(event.Bids, Bid{Price: item[0], Quantity: item[1]})
			}
		}
		for _, item := range env.Data.Asks {
			if len(item) >= 2 {
				event.Asks = append(event.Asks, Ask{Price: item[0], Quantity: item[1]})
			}
		}
		handler(event)
	}
	// combined stream 回调自行解析 {stream,data} 外层，因此 unwrap=false。
	return wsServeWithConn(cfg.Endpoint, false, rawHandler, errHandler, cfg.Proxy)
}

// WsCombinedPartialDepthServeWithConn 与旧魔改版 WsCombinedPartialDepthServe 行为一致并返回底层连接。
func WsCombinedPartialDepthServeWithConn(symbolLevels map[string]string, handler WsPartialDepthHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	return wsCombinedPartialDepthWithConn(symbolLevels, "", handler, errHandler)
}

func wsCombinedPartialDepthWithConn(symbolLevels map[string]string, updateSpeed string, handler WsPartialDepthHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	endpoint := getCombinedEndpoint()
	for s, l := range symbolLevels {
		endpoint += fmt.Sprintf("%s@depth%s%s", strings.ToLower(s), l, updateSpeed) + "/"
	}
	endpoint = endpoint[:len(endpoint)-1]
	cfg := newWsConfig(endpoint)
	rawHandler := func(message []byte) {
		var env struct {
			Stream string `json:"stream"`
			Data   struct {
				LastUpdateID int64      `json:"lastUpdateId"`
				Bids         [][]string `json:"bids"`
				Asks         [][]string `json:"asks"`
			} `json:"data"`
		}
		if err := json.Unmarshal(message, &env); err != nil {
			errHandler(err)
			return
		}
		if env.Stream == "" {
			return
		}
		event := new(WsPartialDepthEvent)
		event.Symbol = strings.ToUpper(strings.Split(env.Stream, "@")[0])
		event.LastUpdateID = env.Data.LastUpdateID
		for _, item := range env.Data.Bids {
			if len(item) >= 2 {
				event.Bids = append(event.Bids, Bid{Price: item[0], Quantity: item[1]})
			}
		}
		for _, item := range env.Data.Asks {
			if len(item) >= 2 {
				event.Asks = append(event.Asks, Ask{Price: item[0], Quantity: item[1]})
			}
		}
		handler(event)
	}
	return wsServeWithConn(cfg.Endpoint, false, rawHandler, errHandler, cfg.Proxy)
}

// WsCombinedKlineServeWithConn 与旧魔改版 WsCombinedKlineServe 行为一致并返回底层连接。
func WsCombinedKlineServeWithConn(symbolIntervalPair map[string]string, handler WsKlineHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	endpoint := getCombinedEndpoint()
	for symbol, interval := range symbolIntervalPair {
		endpoint += fmt.Sprintf("%s@kline_%s", strings.ToLower(symbol), interval) + "/"
	}
	endpoint = endpoint[:len(endpoint)-1]
	cfg := newWsConfig(endpoint)
	rawHandler := func(message []byte) {
		var env struct {
			Stream string          `json:"stream"`
			Data   json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(message, &env); err != nil {
			errHandler(err)
			return
		}
		if env.Stream == "" || len(env.Data) == 0 {
			return
		}
		event := new(WsKlineEvent)
		if err := json.Unmarshal(env.Data, event); err != nil {
			errHandler(err)
			return
		}
		event.Symbol = strings.ToUpper(strings.Split(env.Stream, "@")[0])
		handler(event)
	}
	return wsServeWithConn(cfg.Endpoint, false, rawHandler, errHandler, cfg.Proxy)
}

// WsCombinedBookTickerServeWithConn 与旧魔改版 WsCombinedBookTickerServe 行为一致并返回底层连接。
func WsCombinedBookTickerServeWithConn(symbols []string, handler WsBookTickerHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	endpoint := getCombinedEndpoint()
	for _, s := range symbols {
		endpoint += fmt.Sprintf("%s@bookTicker", strings.ToLower(s)) + "/"
	}
	endpoint = endpoint[:len(endpoint)-1]
	cfg := newWsConfig(endpoint)
	rawHandler := func(message []byte) {
		event := new(WsCombinedBookTickerEvent)
		if err := json.Unmarshal(message, event); err != nil {
			errHandler(err)
			return
		}
		if event.Data != nil {
			handler(event.Data)
		}
	}
	return wsServeWithConn(cfg.Endpoint, false, rawHandler, errHandler, cfg.Proxy)
}

// WsUserDataServeWithConn 与旧魔改版 WsUserDataServe 行为一致并返回底层连接。
func WsUserDataServeWithConn(listenKey string, handler WsUserDataHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	endpoint := fmt.Sprintf("%s/%s", getWsEndpoint(), listenKey)
	cfg := newWsConfig(endpoint)
	rawHandler := func(message []byte) {
		var head struct {
			Event string `json:"e"`
		}
		if err := json.Unmarshal(message, &head); err != nil {
			errHandler(err)
			return
		}
		event := new(WsUserDataEvent)
		if err := json.Unmarshal(message, event); err != nil {
			errHandler(err)
			return
		}
		switch UserDataEventType(head.Event) {
		case UserDataEventTypeOutboundAccountPosition:
			if err := json.Unmarshal(message, &event.AccountUpdate); err != nil {
				errHandler(err)
				return
			}
		case UserDataEventTypeBalanceUpdate:
			if err := json.Unmarshal(message, &event.BalanceUpdate); err != nil {
				errHandler(err)
				return
			}
		case UserDataEventTypeExecutionReport:
			if err := json.Unmarshal(message, &event.OrderUpdate); err != nil {
				errHandler(err)
				return
			}
		case UserDataEventTypeListStatus:
			if err := json.Unmarshal(message, &event.OCOUpdate); err != nil {
				errHandler(err)
				return
			}
		}
		handler(event)
	}
	return wsServeWithConn(cfg.Endpoint, false, rawHandler, errHandler, cfg.Proxy)
}

// WsAvgPriceEvent 是币安 @avgPrice 流的推送事件（上游 go-binance v2 未包含）。
type WsAvgPriceEvent struct {
	Event            string `json:"e"`
	Time             int64  `json:"E"`
	Symbol           string `json:"s"`
	AvgPriceInterval string `json:"i"`
	AvgPrice         string `json:"w"`
	TradeTime        int64  `json:"T"`
}

type WsAvgPriceHandler func(event *WsAvgPriceEvent)

type WsCombinedAvgPriceEvent struct {
	Data   *WsAvgPriceEvent `json:"data"`
	Stream string           `json:"stream"`
}

// WsCombinedAvgPriceServeWithConn 订阅多个 symbol 的 @avgPrice 组合流并返回底层连接。
func WsCombinedAvgPriceServeWithConn(symbols []string, handler WsAvgPriceHandler, errHandler ErrHandler) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	endpoint := getCombinedEndpoint()
	for _, s := range symbols {
		endpoint += fmt.Sprintf("%s@avgPrice", strings.ToLower(s)) + "/"
	}
	endpoint = endpoint[:len(endpoint)-1]
	cfg := newWsConfig(endpoint)
	rawHandler := func(message []byte) {
		event := new(WsCombinedAvgPriceEvent)
		if err := json.Unmarshal(message, event); err != nil {
			errHandler(err)
			return
		}
		if event.Data != nil {
			handler(event.Data)
		}
	}
	return wsServeWithConn(cfg.Endpoint, false, rawHandler, errHandler, cfg.Proxy)
}

// ---------- 通用 WebSocket 基础设施（返回 *websocket.Conn） ----------

func newWsDialer(proxy *string) *websocket.Dialer {
	d := &websocket.Dialer{
		Proxy:            http.ProxyFromEnvironment,
		HandshakeTimeout: 45 * time.Second,
	}
	if proxy != nil {
		if u, err := url.Parse(*proxy); err == nil {
			d.Proxy = http.ProxyURL(u)
		}
	}
	return d
}

func wsStreamName(symbol, suffix string) string {
	return strings.ToUpper(symbol) + suffix
}

func wsServeStreams(baseURL string, streams []string, handler WsHandler, errHandler ErrHandler, proxy *string) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	unwrap := len(streams) > 0
	endpoint := baseURL + "/ws"
	if unwrap {
		endpoint = baseURL + "/stream?streams=" + strings.Join(streams, "/")
	}
	return wsServeWithConn(endpoint, unwrap, handler, errHandler, proxy)
}

func wsServeWithConn(endpoint string, unwrap bool, handler WsHandler, errHandler ErrHandler, proxy *string) (c *websocket.Conn, doneC, stopC chan struct{}, err error) {
	c, _, err = newWsDialer(proxy).Dial(endpoint, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	return wsReadWithConn(c, unwrap, handler, errHandler, nil)
}

const wsConnReadLimit = 655350

func wsReadWithConn(c *websocket.Conn, unwrap bool, handler WsHandler, errHandler ErrHandler, pending [][]byte) (*websocket.Conn, chan struct{}, chan struct{}, error) {
	c.SetReadLimit(wsConnReadLimit)
	doneC := make(chan struct{}, 1)
	stopC := make(chan struct{}, 1)
	go func() {
		defer close(doneC)
		defer c.Close()
		// 与现货 wsServe 一致：开启 keepalive（回复 pong，长时间无服务端 ping 时主动断开）。
		if WebsocketKeepalive {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			keepAliveWithPong(ctx, c, WebsocketTimeout)
		}
		var silent int32
		go func() {
			select {
			case <-stopC:
				atomic.StoreInt32(&silent, 1)
				c.Close()
			case <-doneC:
			}
		}()
		for _, message := range pending {
			handler(message)
		}
		pending = nil
		for {
			_, message, readErr := c.ReadMessage()
			if readErr != nil {
				if atomic.LoadInt32(&silent) == 0 && errHandler != nil {
					errHandler(readErr)
				}
				return
			}
			if unwrap {
				data, parseErr := parseCombinedMessage(message)
				if parseErr != nil {
					if errHandler != nil {
						errHandler(parseErr)
					}
					continue
				}
				if data == nil {
					continue
				}
				message = data
			}
			handler(message)
		}
	}()
	return c, doneC, stopC, nil
}

type combinedStreamMessage struct {
	common.APIError
	Error  *common.APIError `json:"error"`
	Stream string           `json:"stream"`
	Data   json.RawMessage  `json:"data"`
}

// parseCombinedMessage 取出 combined stream 的 data；RPC 确认帧（无 data）返回 nil。
func parseCombinedMessage(message []byte) ([]byte, error) {
	var msg combinedStreamMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		return nil, err
	}
	if msg.Error != nil {
		return nil, msg.Error
	}
	if msg.Code != 0 {
		return nil, &msg.APIError
	}
	if len(msg.Data) == 0 || string(msg.Data) == "null" {
		return nil, nil
	}
	return msg.Data, nil
}

// ---------- RPC 订阅 / 鉴权 ----------

type wsRPCRequest struct {
	Method string   `json:"method"`
	Params []string `json:"params,omitempty"`
	Id     int64    `json:"id"`
}

// 仅在写入期间持有连接引用，断线后无需管理锁的生命周期。
var wsRPCWriteLocks sync.Map // *websocket.Conn -> chan struct{}

func wsRPCWrite(c *websocket.Conn, payload interface{}) error {
	if c == nil {
		return fmt.Errorf("股票 WebSocket 未连接")
	}
	done := make(chan struct{})
	for {
		previous, busy := wsRPCWriteLocks.LoadOrStore(c, done)
		if !busy {
			break
		}
		<-previous.(chan struct{})
	}
	defer close(done)
	defer wsRPCWriteLocks.Delete(c)
	return c.WriteJSON(payload)
}

func wsRPC(c *websocket.Conn, method string, params ...string) error {
	return wsRPCWrite(c, &wsRPCRequest{
		Method: method,
		Params: params,
		Id:     time.Now().UnixNano(),
	})
}

// WsSubscribe 在裸 /ws 连接上动态订阅 stream。
func WsSubscribe(c *websocket.Conn, streams []string) error {
	return wsRPC(c, "SUBSCRIBE", streams...)
}

// WsUnsubscribe 在裸 /ws 连接上取消订阅 stream。
func WsUnsubscribe(c *websocket.Conn, streams []string) error {
	return wsRPC(c, "UNSUBSCRIBE", streams...)
}

// WsAuthenticate 裸 /ws 连接级鉴权（如港股行情流，token 来自 /sapi/v1/equity-hk/wss-token）。
func WsAuthenticate(c *websocket.Conn, token string) error {
	return wsRPC(c, "AUTHENTICATE", token)
}
