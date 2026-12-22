package binance

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adshao/go-binance/v2/common"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func TestEquityWsNumericFields(t *testing.T) {
	var report *EquityOrderReportEvent
	var candle *EquityKline
	var failure error
	h := WsEquityHandler{
		OnOrderReport: func(e *EquityOrderReportEvent) { report = e },
		OnKline:       func(e *EquityKlineEvent) { candle = e.Kline },
		OnError:       func(err error) { failure = err },
	}
	h.Dispatch([]byte(`{"e":"orderReport","i":"o","q":"USD","Q":10.000000001,"p":185.50,"N":null,"fq":5,"FN":927.5,"tc":1856.2,"Z":50,"n":"Regular","s":"partially_filled","S":"buy","T":123,"U":456}`))
	require.NoError(t, failure)
	require.NotNil(t, report)
	require.Equal(t, "USD", report.QuoteAsset)
	require.Equal(t, json.Number("10.000000001"), report.Quantity)
	require.Equal(t, json.Number("185.50"), *report.Price)
	require.Equal(t, json.Number("927.5"), report.FilledQuote)
	require.Nil(t, report.Notional)
	require.Equal(t, "Regular", report.Session)
	require.Equal(t, "buy", report.Side)
	require.Equal(t, "partially_filled", report.Status)
	h.Dispatch([]byte(`{"e":"orderReportV3","ac":"hk_equity","ol":false,"p":null,"Q":100,"q":"HKD"}`))
	require.NoError(t, failure)
	require.NotNil(t, report.OddLot)
	require.False(t, *report.OddLot)
	require.Nil(t, report.Price)
	h.Dispatch([]byte(`{"e":"kline","s":"AAPL","k":{"t":100,"ct":199,"vw":"181.43","x":true}}`))
	require.NoError(t, failure)
	require.Equal(t, int64(199), candle.EndTime)
	require.Equal(t, "181.43", *candle.VWAP)
	h.Dispatch([]byte(`{"id":3,"code":-1124,"msg":"Login required"}`))
	require.ErrorAs(t, failure, new(*common.APIError))
	_, err := parseCombinedMessage([]byte(`{"id":4,"error":{"code":-1125,"msg":"Denied"}}`))
	require.ErrorAs(t, err, new(*common.APIError))
}

func TestHkEquityWsHandshake(t *testing.T) {
	const earlyQuote = `{"e":"quote","E":123,"s":"00700"}`
	for _, reject := range []string{"AUTHENTICATE", "SUBSCRIBE", "success"} {
		t.Run(reject, func(t *testing.T) {
			upgrader := websocket.Upgrader{}
			finished := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer close(finished)
				ws, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					t.Error(err)
					return
				}
				defer ws.Close()
				ws.SetReadDeadline(time.Now().Add(5 * time.Second))
				for i, want := range []string{"AUTHENTICATE", "SUBSCRIBE"} {
					var req wsRPCRequest
					if err := ws.ReadJSON(&req); err != nil {
						t.Error(err)
						return
					}
					if req.Method != want || len(req.Params) != 1 || req.Params[0] != []string{"token", "00700@quote@hk"}[i] {
						t.Errorf("unexpected RPC %+v", req)
						return
					}
					if want == reject {
						ws.WriteJSON(map[string]any{"id": req.Id, "code": -1122, "msg": "rejected"})
						if _, _, err := ws.ReadMessage(); err == nil {
							t.Error("unexpected request after rejection")
						}
						return
					}
					if want == "SUBSCRIBE" {
						ws.WriteMessage(websocket.TextMessage, []byte(earlyQuote))
					}
					ws.WriteJSON(map[string]any{"id": req.Id, "result": nil})
				}
				for i := 0; i < 4; i++ {
					var req wsRPCRequest
					if err := ws.ReadJSON(&req); err != nil || req.Method != "SUBSCRIBE" {
						t.Errorf("subscription: %v %v", req, err)
						return
					}
				}
				ws.WriteMessage(websocket.TextMessage, []byte(`{"e":"quote"}`))
				ws.ReadMessage()
			}))
			defer srv.Close()
			messages := make(chan string)
			conn, done, stop, err := wsHkEquityMarketServe("ws"+strings.TrimPrefix(srv.URL, "http"), "token", []string{"00700@quote@hk"}, func(data []byte) { messages <- string(data) }, func(err error) { t.Error(err) })
			if reject != "success" {
				require.ErrorAs(t, err, new(*common.APIError))
				require.Nil(t, conn)
			} else {
				require.NoError(t, err)
				defer conn.Close()
				var wg sync.WaitGroup
				for i := 0; i < 4; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						if err := WsSubscribe(conn, []string{"price@hk"}); err != nil {
							t.Error(err)
						}
					}()
				}
				wg.Wait()
				for _, want := range []string{earlyQuote, `{"e":"quote"}`} {
					select {
					case message := <-messages:
						require.Equal(t, want, message)
					case <-time.After(5 * time.Second):
						t.Fatal("missing quote")
					}
				}
				close(stop)
				select {
				case <-done:
				case <-time.After(5 * time.Second):
					t.Fatal("did not stop")
				}
				_, held := wsRPCWriteLocks.Load(conn)
				require.False(t, held)
			}
			select {
			case <-finished:
			case <-time.After(5 * time.Second):
				t.Fatal("connection leaked")
			}
		})
	}
}
