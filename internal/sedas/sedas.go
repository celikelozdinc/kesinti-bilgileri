package sedas

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const pageSize = 100

// Outage is one planned-outage row. Names stay in the spelling the site returned.
type Outage struct {
	Code          string `json:"ZPKNO"` // planli kesinti no
	City          string `json:"ZIL"`
	District      string `json:"ZILCE"`
	Neighbourhood string `json:"ZMAHALLE"`
	Streets       string `json:"ZCSBM"` // cadde sokak bulvar meydan
	Date          string `json:"ZPLANTAR"`
	Start         string `json:"ZBASSAAT"`
	End           string `json:"ZBITSAAT"`
}

// Query is one district over a date range. The endpoint comes from config.
type Query struct {
	Endpoint      string
	City          string
	District      string
	Neighbourhood string
	From          time.Time
	To            time.Time
}

type response struct {
	Data   []Outage        `json:"Data"`
	Total  int             `json:"Total"`
	Errors json.RawMessage `json:"Errors"`
}

// Fetch posts the configured endpoint and follows every page for one district.
func Fetch(ctx context.Context, client *http.Client, q Query) ([]Outage, error) {
	if client == nil {
		slog.Error("sedas http client is nil")
		return nil, fmt.Errorf("http client is required")
	}
	slog.Info("sedas http client is set")

	q.Endpoint = strings.TrimSpace(q.Endpoint)
	q.City = strings.TrimSpace(q.City)
	q.District = strings.TrimSpace(q.District)
	q.Neighbourhood = strings.TrimSpace(q.Neighbourhood)
	if q.Endpoint == "" {
		slog.Error("sedas endpoint is empty")
		return nil, fmt.Errorf("endpoint is required")
	}
	slog.Info("sedas endpoint is set", "endpoint", q.Endpoint)
	if q.City == "" {
		slog.Error("sedas city is empty")
		return nil, fmt.Errorf("city is required")
	}
	slog.Info("sedas city is set", "city", q.City)
	if q.District == "" {
		slog.Error("sedas district is empty")
		return nil, fmt.Errorf("district is required")
	}
	slog.Info("sedas district is set", "district", q.District)
	if q.Neighbourhood == "" {
		slog.Error("sedas neighbourhood is empty")
		return nil, fmt.Errorf("neighbourhood is required")
	}
	slog.Info("sedas neighbourhood is set", "neighbourhood", q.Neighbourhood)
	if q.From.IsZero() || q.To.IsZero() {
		slog.Error("sedas date is missing", "from", q.From, "to", q.To)
		return nil, fmt.Errorf("from and to are required")
	}
	slog.Info("sedas dates are set", "from", q.From.Format("2006-01-02"), "to", q.To.Format("2006-01-02"))
	if q.To.Before(q.From) {
		slog.Error("sedas to is before from", "from", q.From.Format("2006-01-02"), "to", q.To.Format("2006-01-02"))
		return nil, fmt.Errorf("to is before from")
	}
	slog.Info("sedas date range is in order", "from", q.From.Format("2006-01-02"), "to", q.To.Format("2006-01-02"))

	var all []Outage
	for pageNo := 1; ; pageNo++ {
		resp, err := fetchPage(ctx, client, q, pageNo)
		if err != nil {
			slog.Error("sedas page failed", "page", pageNo, "err", err)
			return nil, err
		}
		slog.Info("sedas page read", "page", pageNo, "rows", len(resp.Data), "total", resp.Total, "collected", len(all)+len(resp.Data))
		all = append(all, resp.Data...)
		if len(resp.Data) == 0 {
			slog.Info("sedas page is empty", "page", pageNo)
			break
		}
		slog.Info("sedas page has rows", "page", pageNo, "rows", len(resp.Data))
		if len(resp.Data) < pageSize {
			slog.Info("sedas page is the last page", "page", pageNo, "rows", len(resp.Data))
			break
		}
		slog.Info("sedas page is full", "page", pageNo, "pageSize", pageSize)
		if resp.Total > 0 && len(all) >= resp.Total {
			slog.Info("sedas collected the reported total", "collected", len(all), "total", resp.Total)
			break
		}
		slog.Info("sedas has another page", "collected", len(all), "total", resp.Total)
	}

	if len(all) == 0 {
		slog.Info("sedas returned no outages", "city", q.City, "district", q.District)
		return all, nil
	}
	slog.Info("sedas returned outages", "count", len(all), "city", q.City, "district", q.District)
	for i, row := range all {
		slog.Info("sedas outage", "index", i, "code", row.Code, "city", row.City, "district", row.District, "date", row.Date, "start", row.Start, "end", row.End)
	}
	return all, nil
}

func fetchPage(ctx context.Context, client *http.Client, q Query, pageNo int) (response, error) {
	form := url.Values{}
	form.Set("page", strconv.Itoa(pageNo))
	form.Set("pageSize", strconv.Itoa(pageSize))
	form.Set("City", q.City)
	form.Set("District", q.District)
	form.Set("Quarter", q.Neighbourhood)
	form.Set("StartDate", q.From.Format("2006-01-02"))
	form.Set("EndDate", q.To.Format("2006-01-02"))
	slog.Info("sedas posting page", "endpoint", q.Endpoint, "page", pageNo, "city", q.City, "district", q.District, "neighbourhood", q.Neighbourhood, "from", form.Get("StartDate"), "to", form.Get("EndDate"))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, q.Endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		slog.Error("sedas request build failed", "endpoint", q.Endpoint, "err", err)
		return response{}, err
	}
	slog.Info("sedas request built", "endpoint", q.Endpoint, "page", pageNo)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("User-Agent", "kesinti-bilgileri")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")

	res, err := client.Do(req)
	if err != nil {
		slog.Error("sedas request failed", "endpoint", q.Endpoint, "page", pageNo, "err", err)
		return response{}, err
	}
	defer res.Body.Close()
	slog.Info("sedas response received", "page", pageNo, "status", res.Status)

	body, err := io.ReadAll(res.Body)
	if err != nil {
		slog.Error("sedas body read failed", "page", pageNo, "err", err)
		return response{}, err
	}
	slog.Info("sedas body read", "page", pageNo, "bytes", len(body))
	if res.StatusCode != http.StatusOK {
		slog.Error("sedas status is not OK", "page", pageNo, "status", res.Status)
		return response{}, fmt.Errorf("sedas %s", res.Status)
	}
	slog.Info("sedas status is OK", "page", pageNo)

	var parsed response
	if err := json.Unmarshal(body, &parsed); err != nil {
		slog.Error("sedas json unmarshal failed", "page", pageNo, "err", err)
		return response{}, err
	}
	slog.Info("sedas json unmarshaled", "page", pageNo, "total", parsed.Total, "rows", len(parsed.Data))
	if len(parsed.Errors) > 0 && string(parsed.Errors) != "null" {
		slog.Error("sedas page returned an error", "page", pageNo, "errors", string(parsed.Errors))
		return response{}, fmt.Errorf("sedas: %s", parsed.Errors)
	}
	slog.Info("sedas page has no error", "page", pageNo)
	if parsed.Data == nil {
		slog.Info("sedas page data is nil", "page", pageNo)
		parsed.Data = []Outage{}
	} else {
		slog.Info("sedas page data is present", "page", pageNo, "rows", len(parsed.Data))
	}
	return parsed, nil
}
