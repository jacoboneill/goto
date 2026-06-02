package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

type Analytics struct {
	Title     sql.NullString
	URL       string
	Clicks24H int
	Clicks7D  int
}

func AnalyticsController(ctx context.Context, token string) (*Analytics, error) {
	res, err := Queries.GetAnalytics(ctx, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w, %w", ErrTokenNotFound, err)
		}
		return nil, err
	}

	return &Analytics{
		Title:     res.Title,
		URL:       res.Url,
		Clicks24H: int(res.Clicks24H),
		Clicks7D:  int(res.Clicks7D),
	}, nil
}

func analyticsDashboardString(token string, analytics *Analytics) string {
	const padding = "  "
	colsWidth := func(n, c int) int {
		return n*c + (n-1)*(2*len(padding)+1)
	}

	maxWidth := max(
		len(analytics.Title.String),
		len(fmt.Sprintf("Token  %s", token)),
		len(fmt.Sprintf("URL    %s", analytics.URL)),
		colsWidth(2, max(len("24h clicks"), len("7d clicks"))),
		colsWidth(2, max(len(fmt.Sprintf("%d", analytics.Clicks24H)), len(fmt.Sprintf("%d", analytics.Clicks7D)))),
	)

	writeRow := func(b *strings.Builder, data ...string) {
		var queue [][]string
		for _, d := range data {
			for i, l := range strings.Split(d, "\n") {
				if len(queue) <= i {
					queue = append(queue, []string{l})
				} else {
					queue[i] = append(queue[i], l)
				}
			}
		}

		for _, line := range queue {
			n := len(line)
			inner := maxWidth + len(padding)*2
			avail := inner - (n - 1) - len(padding)*2*n
			base := avail / n
			rem := avail % n
			for i, cellLine := range line {
				cellWidth := base
				if i == n-1 {
					cellWidth += rem
				}
				b.WriteString("│" + padding)
				b.WriteString(cellLine)
				b.WriteString(strings.Repeat(" ", cellWidth-len([]rune(cellLine))))
				b.WriteString(padding)
			}
			b.WriteString("│\n")
		}
	}

	var b strings.Builder

	// Two-column split position, mirroring writeRow's cell layout so the
	// internal joints line up with the middle │ of a two-column row.
	inner := maxWidth + len(padding)*2
	sepLeft := len(padding)*2 + (inner-1-len(padding)*2*2)/2
	sepRight := inner - sepLeft - 1

	// writeSeparator draws a horizontal divider between a row of topCount
	// columns above and bottomCount columns below. A count of 0 means there
	// is no row on that side, turning the edges into box corners. A side split
	// into 2 columns contributes an internal joint at the column boundary.
	writeSeparator := func(topCount, bottomCount int) {
		var lEdge, rEdge string
		switch {
		case topCount == 0:
			lEdge, rEdge = "┌", "┐"
		case bottomCount == 0:
			lEdge, rEdge = "└", "┘"
		default:
			lEdge, rEdge = "├", "┤"
		}

		var mid string
		switch {
		case topCount == 2 && bottomCount == 2:
			mid = "┼"
		case topCount == 2:
			mid = "┴"
		case bottomCount == 2:
			mid = "┬"
		}

		b.WriteString(lEdge)
		if mid == "" {
			b.WriteString(strings.Repeat("─", inner))
		} else {
			b.WriteString(strings.Repeat("─", sepLeft))
			b.WriteString(mid)
			b.WriteString(strings.Repeat("─", sepRight))
		}
		b.WriteString(rEdge)
		b.WriteString("\n")
	}

	// Top Border
	writeSeparator(0, 1)

	// Title
	if analytics.Title.Valid {
		writeRow(&b, analytics.Title.String)
		writeSeparator(1, 1)
	}

	// Metadata
	writeRow(&b, fmt.Sprintf("Token  %s\nURL    %s", token, analytics.URL))
	writeSeparator(1, 2)

	// Analytics
	writeRow(&b, fmt.Sprintf("24h clicks\n%d", analytics.Clicks24H), fmt.Sprintf("7d clicks\n%d", analytics.Clicks7D))
	writeSeparator(2, 0)
	return b.String()
}

func AnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	analytics, err := AnalyticsController(r.Context(), token)
	if err != nil {
		if errors.Is(err, ErrTokenNotFound) {
			slog.Warn("user attempted to get analytics on non-existent token", "token", token)
			http.Error(w, "bad request", http.StatusBadRequest)
		} else {
			slog.Error("internal server error", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	slog.Info("user requested stats", "token", token)
	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte(analyticsDashboardString(token, analytics))); err != nil {
		slog.Error("server failed to respond", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
