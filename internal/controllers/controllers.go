package controllers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jacoboneill/goto/internal/db"
)

type (
	Store interface {
		GetURL(context.Context, string) (string, error)
		AddTimestamp(context.Context, string) error
		TokenExists(context.Context, string) (bool, error)
		CreateURL(context.Context, db.CreateURLParams) error
		GetAnalytics(context.Context, string) (db.GetAnalyticsRow, error)
	}
	Controller struct {
		store Store
	}
)

var (
	ErrTokenNotFound         = errors.New("token not found")
	ErrUniqueTokenGeneration = errors.New("failed to generate unique token")
)

func New(s Store) *Controller {
	return &Controller{store: s}
}

func (c *Controller) Redirect(ctx context.Context, token string) (string, error) {
	url, err := c.store.GetURL(ctx, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = fmt.Errorf("%w, %w", ErrTokenNotFound, err)
		}
		return "", err
	}
	return url, nil
}

func (c *Controller) RedirectTimestamp(ctx context.Context, token string) error {
	return c.store.AddTimestamp(ctx, token)
}

func (c *Controller) NewURL(ctx context.Context, url string, title *string) (string, error) {
	token, err := c.generateUniqueToken(ctx)
	if err != nil {
		return "", fmt.Errorf("%w, %w", ErrUniqueTokenGeneration, err)
	}

	createURLParams := db.CreateURLParams{
		Token: token,
		Url:   url,
	}
	if title != nil {
		createURLParams.Title = sql.NullString{String: *title, Valid: true}
	}

	if err := c.store.CreateURL(ctx, createURLParams); err != nil {
		return "", err
	}

	return token, nil
}

type Analytics struct {
	Title     sql.NullString
	URL       string
	Clicks24H int
	Clicks7D  int
}

func (c *Controller) Analytics(ctx context.Context, token string) (*Analytics, error) {
	res, err := c.store.GetAnalytics(ctx, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = fmt.Errorf("%w, %w", ErrTokenNotFound, err)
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
