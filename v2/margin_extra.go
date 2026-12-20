package binance

import (
	"context"
	"encoding/json"
	"net/http"
)

// ---------- Cross Margin Data（旧魔改补充接口） ----------

func (c *Client) NewGetCrossMarginDataService() *GetCrossMarginDataService {
	return &GetCrossMarginDataService{c: c}
}

type GetCrossMarginDataService struct {
	c        *Client
	vipLevel int
	coin     string
}

func (s *GetCrossMarginDataService) VipLevel(vipLevel int) *GetCrossMarginDataService {
	s.vipLevel = vipLevel
	return s
}

func (s *GetCrossMarginDataService) Coin(coin string) *GetCrossMarginDataService {
	s.coin = coin
	return s
}

func (s *GetCrossMarginDataService) Do(ctx context.Context, opts ...RequestOption) (res []*CrossMarginData, err error) {
	r := &request{
		method:   http.MethodGet,
		endpoint: "/sapi/v1/margin/crossMarginData",
		secType:  secTypeSigned,
	}
	if s.vipLevel > 0 {
		r.setParam("vipLevel", s.vipLevel)
	}
	if s.coin != "" {
		r.setParam("coin", s.coin)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	if err != nil {
		return []*CrossMarginData{}, err
	}
	res = make([]*CrossMarginData, 0)
	if err = json.Unmarshal(data, &res); err != nil {
		return []*CrossMarginData{}, err
	}
	return res, nil
}

type CrossMarginData struct {
	VipLevel        int      `json:"vipLevel"`
	Coin            string   `json:"coin"`
	TransferIn      bool     `json:"transferIn"`
	Borrowable      bool     `json:"borrowable"`
	DailyInterest   string   `json:"dailyInterest"`
	YearlyInterest  string   `json:"yearlyInterest"`
	BorrowLimit     string   `json:"borrowLimit"`
	MarginablePairs []string `json:"marginablePairs"`
}
