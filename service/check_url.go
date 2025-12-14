package service

import (
	"context"
	"errors"
	"net/http"
	"time"

	checker "github.com/impruthvi/pulse-check-apis/checker/v1"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func (s *service) CheckURL(ctx context.Context, req *checker.CheckURLRequest) (*checker.CheckURLResponse, error) {
	tracer := otel.Tracer("checkerd")
	ctx, span := tracer.Start(ctx, "CheckURL")
	defer span.End()

	url := req.GetUrl()
	monitorID := req.GetMonitorId()

	span.SetAttributes(
		attribute.String("monitor.id", monitorID),
		attribute.String("monitor.url", url),
	)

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
		span.SetAttributes(
			attribute.Int("http.status_code", resp.StatusCode),
		)
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
			status = "UP"
		}
	}

	if err != nil {
		span.RecordError(err)
	}

	span.SetAttributes(
		attribute.String("monitor.status", status),
		attribute.Int64("monitor.response_time_ms", elapsed.Milliseconds()),
	)

	return &checker.CheckURLResponse{
		MonitorId:      monitorID,
		Status:         status,
		ResponseTimeMs: elapsed.Milliseconds(),
		CheckedAt:      time.Now().Unix(),
	}, nil
}
