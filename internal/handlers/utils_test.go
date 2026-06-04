package handlers

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/jacoboneill/goto/internal/controllers"
)

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name string
		url  *string
		want string
		err  error
	}{
		{"valid https", new("https://www.example.com"), "https://www.example.com", nil},
		{"valid http", new("http://www.example.com"), "http://www.example.com", nil},
		{"bad scheme", new("ftp://www.example.com"), "", ErrInvalidURLScheme},
		{"missing url", nil, "", ErrInvalidURL},
		{"malformed url", new("://"), "", ErrParseRequestURI},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateURL(tt.url)
			if !errors.Is(err, tt.err) {
				t.Fatalf("got error %v, want %v", err, tt.err)
			}
			if got != tt.want {
				t.Errorf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestAnalyticsDashboardBuilder(t *testing.T) {
	tests := []struct {
		name      string
		analytics *controllers.Analytics
	}{
		{"with title", &controllers.Analytics{
			Title: sql.NullString{String: "Example", Valid: true},
			URL:   "http://www.example.com",
		}},
		{"without title", &controllers.Analytics{
			URL: "http://www.example.com",
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const token = "abc123"
			tt.analytics.Clicks24H = 456
			tt.analytics.Clicks7D = 789

			dashboard := analyticsDashboardBuilder(token, tt.analytics)
			if tt.analytics.Title.Valid && !strings.Contains(dashboard, tt.analytics.Title.String) {
				t.Errorf("dashboard does not contain title %q", tt.analytics.Title.String)
			}
			if !strings.Contains(dashboard, "Token") {
				t.Errorf("dashboard does not contain label for \"Token\"")
			}
			if !strings.Contains(dashboard, token) {
				t.Errorf("dashboard does not contain token %q", token)
			}
			if !strings.Contains(dashboard, "URL") {
				t.Errorf("dashboard does not contain label for \"URL\"")
			}
			if !strings.Contains(dashboard, tt.analytics.URL) {
				t.Errorf("dashboard does not contain URL %q", tt.analytics.URL)
			}
			if !strings.Contains(dashboard, "24h clicks") {
				t.Errorf("dashboard does not contain label for \"24h clicks\"")
			}
			if !strings.Contains(dashboard, strconv.Itoa(tt.analytics.Clicks24H)) {
				t.Errorf("dashboard does not contain 24h clicks analytic: %d", tt.analytics.Clicks24H)
			}
			if !strings.Contains(dashboard, "7d clicks") {
				t.Errorf("dashboard does not contain label for \"7d clicks\"")
			}
			if !strings.Contains(dashboard, strconv.Itoa(tt.analytics.Clicks7D)) {
				t.Errorf("dashboard does not contain 7d clicks analytic: %d", tt.analytics.Clicks7D)
			}
		})
	}
}
