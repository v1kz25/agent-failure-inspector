package report

import (
	"math"
	"time"

	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
)

type statistics struct {
	ObservedErrors           int    `json:"observedErrors"`
	APIRetriesWithHTTPStatus int    `json:"apiRetriesWithHttpStatus"`
	APIHTTPTimeouts          *int   `json:"apiHttpTimeouts"`
	ObservedSpanMillis       *int64 `json:"observedSpanMillis"`
	LimitedCapture           bool   `json:"limitedCapture"`
}

func summarize(events []normalize.Event) statistics {
	if len(events) == 0 {
		return statistics{LimitedCapture: true}
	}
	lastEvent := events[len(events)-1]
	summary := statistics{
		LimitedCapture: events[0].Kind != normalize.SessionStart || lastEvent.Kind != normalize.TurnResult ||
			(lastEvent.Outcome != normalize.OK && lastEvent.Outcome != normalize.Error),
	}
	var first, last *time.Time
	firstLine := 0
	distinctLines, clockUncertain := false, false
	timeouts := 0
	for _, event := range events {
		if event.Outcome == normalize.Error {
			summary.ObservedErrors++
		}
		if event.Kind == normalize.APIRetry && event.Retry != nil && event.Retry.HTTPStatus != nil {
			summary.APIRetriesWithHTTPStatus++
			switch *event.Retry.HTTPStatus {
			case 408, 504:
				timeouts++
			}
		}
		if event.Kind == normalize.Gap || event.Kind == normalize.StreamError || len(event.Notes) > 0 || event.Outcome == normalize.Unknown {
			summary.LimitedCapture = true
		}
		stamp := event.Timestamp
		if stamp == nil {
			continue
		}
		if first == nil {
			first, firstLine = stamp, event.Ref.Line
		}
		if last != nil && stamp.Before(*last) {
			clockUncertain = true
		}
		distinctLines = distinctLines || event.Ref.Line != firstLine
		last = stamp
	}
	if summary.APIRetriesWithHTTPStatus > 0 {
		summary.APIHTTPTimeouts = &timeouts
	}
	if !summary.LimitedCapture && !clockUncertain && distinctLines {
		elapsed := last.Sub(*first)
		if elapsed < math.MaxInt64 {
			span := elapsed.Milliseconds()
			summary.ObservedSpanMillis = &span
		}
	}
	return summary
}
