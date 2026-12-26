// Package igdb reads covers and ratings from IGDB.
package igdb

import (
	"context"
	"encoding/json"
	"fmt"
	"gameroo/config"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	tokenURL = "https://id.twitch.tv/oauth2/token" //nolint:gosec // an address, not a secret
	gamesURL = "https://api.igdb.com/v4/games"
	coverURL = "https://images.igdb.com/igdb/image/upload/t_cover_big/"

	gameFields  = "name,url,summary,first_release_date,game_type,cover.image_id,aggregated_rating,aggregated_rating_count,rating,rating_count"
	searchLimit = 100
	// MaxIDs is the most games that one GamesByID call can return.
	MaxIDs = 500

	// IGDB allows 4 requests per second.
	requestInterval = 260 * time.Millisecond
	tokenMargin     = time.Minute
	maxResponse     = 5 << 20
)

type IGDBInterface interface {
	SearchGames(ctx context.Context, name string) ([]Game, error)
	GamesByID(ctx context.Context, ids []int64) ([]Game, error)
}

var _ IGDBInterface = (*Client)(nil)

// Game is a game on IGDB. The ratings go from 0 to 100. AggregatedRating comes from critics and Rating from players.
type Game struct {
	ID                    int64    `json:"id"`
	Name                  string   `json:"name"`
	URL                   string   `json:"url"`
	Summary               string   `json:"summary"`
	FirstReleaseDate      int64    `json:"first_release_date"`
	Type                  GameType `json:"game_type"`
	Cover                 Cover    `json:"cover"`
	AggregatedRating      float64  `json:"aggregated_rating"`
	AggregatedRatingCount int32    `json:"aggregated_rating_count"`
	Rating                float64  `json:"rating"`
	RatingCount           int32    `json:"rating_count"`
}

type Cover struct {
	ImageID string `json:"image_id"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// ReleaseDate returns the zero time when the date is not known.
func (g Game) ReleaseDate() time.Time {
	if g.FirstReleaseDate == 0 {
		return time.Time{}
	}
	return time.Unix(g.FirstReleaseDate, 0).UTC()
}

func CoverURL(imageID string) string {
	return coverURL + url.PathEscape(imageID) + ".jpg"
}

// Client is not safe for concurrent use. The sync job is its only user.
type Client struct {
	cfg         config.IGDBConfig
	http        *http.Client
	token       string
	tokenEnd    time.Time
	nextRequest time.Time
}

func NewClient(cfg config.IGDBConfig, httpClient *http.Client) *Client {
	return &Client{cfg: cfg, http: httpClient}
}

func (c *Client) SearchGames(ctx context.Context, name string) ([]Game, error) {
	term := strings.NewReplacer(`\`, " ", `"`, " ").Replace(name)
	return c.games(ctx, fmt.Sprintf(`search "%s"; fields %s; limit %d;`, term, gameFields, searchLimit))
}

func (c *Client) GamesByID(ctx context.Context, ids []int64) ([]Game, error) {
	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = strconv.FormatInt(id, 10)
	}
	return c.games(ctx, fmt.Sprintf(`where id = (%s); fields %s; limit %d;`, strings.Join(list, ","), gameFields, MaxIDs))
}

func (c *Client) games(ctx context.Context, query string) ([]Game, error) {
	if err := c.authenticate(ctx); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gamesURL, strings.NewReader(query))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Client-Id", c.cfg.ClientID)
	req.Header.Set("Authorization", "Bearer "+c.token)

	var games []Game
	if err := c.do(req, &games); err != nil {
		return nil, fmt.Errorf("igdb games: %w", err)
	}
	return games, nil
}

func (c *Client) authenticate(ctx context.Context) error {
	if c.token != "" && time.Now().Before(c.tokenEnd) {
		return nil
	}

	// The secret goes in the body, because an HTTP error shows the address.
	form := url.Values{
		"client_id":     {c.cfg.ClientID},
		"client_secret": {c.cfg.ClientSecret},
		"grant_type":    {"client_credentials"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var token tokenResponse
	if err := c.do(req, &token); err != nil {
		return fmt.Errorf("twitch login: %w", err)
	}
	c.token = token.AccessToken
	c.tokenEnd = time.Now().Add(time.Duration(token.ExpiresIn)*time.Second - tokenMargin)
	return nil
}

func (c *Client) do(req *http.Request, into any) error {
	if err := c.waitTurn(req.Context()); err != nil {
		return err
	}

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode == http.StatusUnauthorized {
		c.token = ""
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, maxResponse)).Decode(into)
}

func (c *Client) waitTurn(ctx context.Context) error {
	timer := time.NewTimer(time.Until(c.nextRequest))
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		c.nextRequest = time.Now().Add(requestInterval)
		return nil
	}
}
