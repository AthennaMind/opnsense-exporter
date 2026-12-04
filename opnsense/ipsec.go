package opnsense

import (
	"encoding/json"
	"strconv"
	"strings"
)

type ipsecSearchResponse struct {
	Rows []struct {
		Phase1desc  string     `json:"phase1desc"`
		Connected   bool       `json:"connected"`
		IkeId       string     `json:"ikeid"`
		Name        string     `json:"name"`
		InstallTime string     `json:"install-time"`
		BytesIn     flexUint64 `json:"bytes-in"`
		BytesOut    flexUint64 `json:"bytes-out"`
		PacketsIn   flexUint64 `json:"packets-in"`
		PacketsOut  flexUint64 `json:"packets-out"`
	} `json:"rows"`
	RowCount int `json:"rowCount"`
	Total    int `json:"total"`
	Current  int `json:"current"`
}

type ipsecPhase2 struct {
	Phase2desc  string
	Name        string
	SpiIn       string
	SpiOut      string
	InstallTime int
	RekeyTime   int
	LifeTime    int
	BytesIn     Counter
	BytesOut    Counter
	PacketsIn   Counter
	PacketsOut  Counter
}

type ipsecPhase2SearchResponse struct {
	Rows []struct {
		Phase2desc  string     `json:"phase2desc"`
		Name        string     `json:"name"`
		SpiIn       string     `json:"spi-in"`
		SpiOut      string     `json:"spi-out"`
		InstallTime string     `json:"install-time"`
		RekeyTime   string     `json:"rekey-time"`
		LifeTime    string     `json:"life-time"`
		BytesIn     flexUint64 `json:"bytes-in"`
		BytesOut    flexUint64 `json:"bytes-out"`
		PacketsIn   flexUint64 `json:"packets-in"`
		PacketsOut  flexUint64 `json:"packets-out"`
	} `json:"rows"`
}

type IPsec struct {
	Phase1desc  string
	Connected   int
	IkeId       string
	Name        string
	InstallTime int
	BytesIn     Counter
	BytesOut    Counter
	PacketsIn   Counter
	PacketsOut  Counter
	Phase2      []ipsecPhase2
}

type IPsecPhase1 struct {
	Rows []IPsec
}

func (c *Client) FetchIPsecPhase2(ikeId string) (ipsecPhase2SearchResponse, *APICallError) {
	var resp ipsecPhase2SearchResponse

	url, ok := c.endpoints["ipsecPhase2"]

	if !ok {
		return resp, &APICallError{
			Endpoint:   "ipsecPhase2",
			Message:    "endpoint not found in client endpoints",
			StatusCode: 0,
		}
	}

	body := map[string]string{"id": ikeId}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return resp, &APICallError{
			Endpoint:   "ipsecPhase2",
			Message:    "failed to marshal body",
			StatusCode: 0,
		}
	}

	if err := c.do("POST", url, strings.NewReader(string(bodyBytes)), &resp); err != nil {
		return resp, err
	}

	return resp, nil
}

func (c *Client) FetchIPsecPhase1() (IPsecPhase1, *APICallError) {
	var resp ipsecSearchResponse
	var data IPsecPhase1

	url, ok := c.endpoints["ipsecPhase1"]
	if !ok {
		return data, &APICallError{
			Endpoint:   "ipsecPhase1",
			Message:    "endpoint not found in client endpoints",
			StatusCode: 0,
		}
	}

	if err := c.do("GET", url, nil, &resp); err != nil {
		return data, err
	}

	for _, v := range resp.Rows {
		p1Counter := func(field string, value flexUint64) Counter {
			return c.counter(url, "rows."+v.Name+"."+field, value)
		}

		installTime, err := strconv.Atoi(v.InstallTime)
		if err != nil {
			installTime = 0
		}

		phase2Rows := []ipsecPhase2{}
		phase2, err2 := c.FetchIPsecPhase2(v.IkeId)
		if err2 != nil {
			c.log.Error("failed to fetch ipsec phase2", "error", err2)
		} else {
			for _, v2 := range phase2.Rows {
				p2InstallTime, err := strconv.Atoi(v2.InstallTime)
				if err != nil {
					p2InstallTime = 0
				}
				rekeyTime, err := strconv.Atoi(v2.RekeyTime)
				if err != nil {
					rekeyTime = 0
				}
				lifeTime, err := strconv.Atoi(v2.LifeTime)
				if err != nil {
					lifeTime = 0
				}
				p2Counter := func(field string, value flexUint64) Counter {
					return c.counter(c.endpoints["ipsecPhase2"], "rows."+v2.Name+"."+field, value)
				}
				phase2Rows = append(phase2Rows, ipsecPhase2{
					Phase2desc:  v2.Phase2desc,
					Name:        v2.Name,
					SpiIn:       v2.SpiIn,
					SpiOut:      v2.SpiOut,
					InstallTime: p2InstallTime,
					RekeyTime:   rekeyTime,
					LifeTime:    lifeTime,
					BytesIn:     p2Counter("bytes-in", v2.BytesIn),
					BytesOut:    p2Counter("bytes-out", v2.BytesOut),
					PacketsIn:   p2Counter("packets-in", v2.PacketsIn),
					PacketsOut:  p2Counter("packets-out", v2.PacketsOut),
				})
			}
		}
		data.Rows = append(data.Rows, IPsec{
			Phase1desc:  v.Phase1desc,
			IkeId:       v.IkeId,
			Name:        v.Name,
			InstallTime: installTime,
			BytesIn:     p1Counter("bytes-in", v.BytesIn),
			BytesOut:    p1Counter("bytes-out", v.BytesOut),
			PacketsIn:   p1Counter("packets-in", v.PacketsIn),
			PacketsOut:  p1Counter("packets-out", v.PacketsOut),
			Connected:   parseBoolToInt(v.Connected),
			Phase2:      phase2Rows,
		})
	}

	return data, nil
}
