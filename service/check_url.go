package service

import (
	"context"
	"errors"
	"net/http"
	"time"

	checker "github.com/impruthvi/pulse-check-apis/checker/v1"
)

func (s *service) CheckURL(ctx context.Context, req *checker.CheckURLRequest) (*checker.CheckURLResponse, error) {
	url := req.GetUrl()
	monitorID := req.GetMonitorId()

	if monitorID == "" {
		return nil, errors.New("monitor_id is required")
	}
	if url == "" {
		return nil, errors.New("url is required")
	}

	start := time.Now()

	client := http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url)
	elapsed := time.Since(start)

	status := "DOWN"
	if resp != nil {
		defer resp.Body.Close()
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
			status = "UP"
		}
	}

	return &checker.CheckURLResponse{
		MonitorId:      monitorID,
		Status:         status,
		ResponseTimeMs: elapsed.Milliseconds(),
		CheckedAt:      time.Now().Unix(),
	}, nil
}
