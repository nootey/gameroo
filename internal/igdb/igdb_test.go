package igdb_test

import (
	"fmt"
	"gameroo/config"
	"gameroo/internal/igdb"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTrip func(req *http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func respond(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}

func newClient(games func(req *http.Request, body string) *http.Response, logins *int) *igdb.Client {
	return igdb.NewClient(config.IGDBConfig{ClientID: "id", ClientSecret: "hush"}, &http.Client{
		Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			if req.URL.Host == "id.twitch.tv" {
				*logins++
				return respond(http.StatusOK, `{"access_token":"abc","expires_in":5000}`), nil
			}
			return games(req, string(body)), nil
		}),
	})
}

func TestSearchGames(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logins := 0
		client := newClient(func(req *http.Request, body string) *http.Response {
			assert.Equal(t, "id", req.Header.Get("Client-Id"))
			assert.Equal(t, "Bearer abc", req.Header.Get("Authorization"))
			assert.Contains(t, body, `search " Hades  2";`)
			return respond(http.StatusOK, `[{"id":7,"name":"Hades II","game_type":0,"first_release_date":1758758400,
			"cover":{"image_id":"co1"},"aggregated_rating":94.5,"aggregated_rating_count":9,"rating":91,"rating_count":80}]`)
		}, &logins)

		games, err := client.SearchGames(t.Context(), `"Hades" 2`)
		require.NoError(t, err)
		_, err = client.SearchGames(t.Context(), `"Hades" 2`)
		require.NoError(t, err)

		require.Len(t, games, 1)
		assert.Equal(t, "co1", games[0].Cover.ImageID)
		assert.InDelta(t, 94.5, games[0].AggregatedRating, 0.001)
		assert.Equal(t, "2025-09-25", games[0].ReleaseDate().Format(time.DateOnly))
		assert.Equal(t, 1, logins, "the token is used again")
	})
}

func TestGamesByID_LogsInAgainAfterUnauthorized(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logins, status := 0, http.StatusUnauthorized
		client := newClient(func(_ *http.Request, body string) *http.Response {
			assert.Contains(t, body, "where id = (1,2);")
			return respond(status, `[]`)
		}, &logins)

		_, err := client.GamesByID(t.Context(), []int64{1, 2})
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "hush")

		status = http.StatusOK
		_, err = client.GamesByID(t.Context(), []int64{1, 2})
		require.NoError(t, err)
		assert.Equal(t, 2, logins)
	})
}

func TestBestMatch(t *testing.T) {
	date := func(year int) int64 { return time.Date(year, 5, 1, 0, 0, 0, 0, time.UTC).Unix() }
	found := []igdb.Game{
		{ID: 1, Name: "Dying Light 2 Stay Human", FirstReleaseDate: date(2022), RatingCount: 900},
		{ID: 2, Name: "Dying Light", FirstReleaseDate: date(2015), RatingCount: 500},
		{ID: 3, Name: "Dying Light", FirstReleaseDate: date(2021), RatingCount: 90, Type: igdb.TypePort},
		{ID: 4, Name: "DARK SOULS™ III", RatingCount: 10},
		{ID: 5, Name: "Tom Clancy's The Division 2", RatingCount: 10},
		{ID: 6, Name: "Lords of the Fallen", FirstReleaseDate: date(2014), RatingCount: 90},
		{ID: 7, Name: "Lords of the Fallen", FirstReleaseDate: date(2023), RatingCount: 10},
		{ID: 8, Name: "Fallout 4: Nuka-World", Type: igdb.TypeDLC},
		{ID: 9, Name: "Mortal Shell II"},
		{ID: 10, Name: "Hades: Fan Remix", Type: 5},
		{ID: 11, Name: "Resident Evil 4", FirstReleaseDate: date(2005), RatingCount: 1700},
		{ID: 12, Name: "Resident Evil 4", FirstReleaseDate: date(2023), RatingCount: 700, Type: igdb.TypeRemake},
		{ID: 13, Name: "God of War Ragnarök", RatingCount: 1200},
		{ID: 14, Name: "9 Kings", RatingCount: 20},
		{ID: 15, Name: "Spider-Man", FirstReleaseDate: date(2002), RatingCount: 160},
		{ID: 16, Name: "Marvel's Spider-Man", FirstReleaseDate: date(2018), RatingCount: 1500},
		{ID: 17, Name: "Marvel's Spider-Man: Turf Wars", Type: igdb.TypeDLC},
		{ID: 18, Name: "Doom Eternal: The Ancient Gods - Part One", Type: igdb.TypeDLC},
		{ID: 19, Name: "Doom Eternal: The Ancient Gods - Part Two", Type: igdb.TypeDLC},
		{ID: 20, Name: "ThroneBreaker", FirstReleaseDate: date(2020)},
		{ID: 21, Name: "Thronebreaker: The Witcher Tales", FirstReleaseDate: date(2018), RatingCount: 187},
		{ID: 22, Name: "Hades II", FirstReleaseDate: date(2025), RatingCount: 180},
		{ID: 23, Name: "Final Fantasy VII Remake Intergrade", Type: igdb.TypeBundle, RatingCount: 120},
		{ID: 24, Name: "Cyberpunk 2077", RatingCount: 1700},
		{ID: 25, Name: "Mega Man 10", FirstReleaseDate: date(2010), RatingCount: 90},
		{ID: 26, Name: "Mega Man X2", FirstReleaseDate: date(1994), RatingCount: 200},
		{ID: 27, Name: "Unreal Tournament", FirstReleaseDate: date(1999), RatingCount: 300},
		{ID: 28, Name: "Unreal Tournament 2004", FirstReleaseDate: date(2004), RatingCount: 250},
		{ID: 29, Name: "Football Manager 2020", FirstReleaseDate: date(2019), RatingCount: 30},
		{ID: 30, Name: "Football Manager 2021", FirstReleaseDate: date(2020), RatingCount: 40},
		{ID: 31, Name: "Doom", FirstReleaseDate: date(1993), RatingCount: 900},
		{ID: 32, Name: "Doom", FirstReleaseDate: date(2016), RatingCount: 1500},
		{ID: 33, Name: "Final Fantasy VII", FirstReleaseDate: date(1997), RatingCount: 1500},
		{ID: 34, Name: "Final Fantasy X", FirstReleaseDate: date(2001), RatingCount: 1100},
		{ID: 35, Name: "Mega Man Zero X", FirstReleaseDate: date(2003), RatingCount: 80},
		{ID: 36, Name: "Mega Man Zero 10", FirstReleaseDate: date(2005), RatingCount: 10},
	}
	tests := []struct {
		name   string
		isDLC  bool
		played int
		want   int64
	}{
		{"Dying Light", false, 2022, 2},
		{"Dark Souls 3", false, 2022, 4},
		{"The Division 2", false, 2022, 5},
		{"Lords of the Fallen (2023)", false, 2024, 7},
		{"Lords of the Fallen", false, 2024, 7},
		{"Lords of the Fallen", false, 2020, 6},
		{"Lords of the Fallen", false, 2022, 6},
		{"Fallout 4 - Nuka World", true, 2022, 8},
		{"Fallout 4 - Nuka World", false, 2022, 0},
		{"Mortal Shell", false, 2022, 0},
		{"Hades", false, 2022, 0},
		{"Resident Evil 4", false, 2020, 11},
		{"Resident Evil 4 Remake", false, 2024, 12},
		{"God of War Ragnarok", false, 2024, 13},
		{"9Kings", false, 2026, 14},
		{"Spider Man 2018", false, 2020, 16},
		{"Spider Man Remastered - Turf Wars", true, 2022, 17},
		{"DOOM Eternal - The Ancient Gods Part 2", true, 2022, 19},
		{"Thronebreaker", false, 2021, 21},
		{"Hades 2", false, 2024, 22},
		{"Hades 2", false, 2015, 0},
		{"Final Fantasy VII Remake Intergrade", false, 2022, 23},
		{"Cyberpunk 2077", false, 2022, 24},
		{"Mega Man X", false, 2022, 0},
		{"Mega Man 10", false, 2022, 25},
		{"Mega Man Zero X", false, 2022, 35},
		{"Mega Man Zero 10", false, 2022, 36},
		{"Unreal Tournament 2004", false, 2022, 28},
		{"Unreal Tournament", false, 2022, 27},
		{"Unreal Tournament (1999)", false, 2022, 27},
		{"Football Manager 2020", false, 2019, 29},
		{"Football Manager 2020", false, 2022, 29},
		{"Football Manager", false, 2022, 0},
		{"Doom (2016)", false, 2022, 32},
		{"Doom 2016", false, 2022, 32},
		{"Doom (1993)", false, 2022, 31},
		{"Final Fantasy 7", false, 2022, 33},
		{"Final Fantasy VII", false, 2022, 33},
		{"Final Fantasy X", false, 2022, 34},
		{"Final Fantasy 10", false, 2022, 34},
		{"Final Fantasy", false, 2022, 0},
		{"!!!", false, 2022, 0},
	}
	for _, test := range tests {
		t.Run(fmt.Sprintf("%s played in %d", test.name, test.played), func(t *testing.T) {
			query := igdb.Query{Name: test.name, IsDLC: test.isDLC, FirstPlayed: time.Unix(date(test.played), 0).AddDate(0, 1, 0)}
			match := igdb.BestMatch(query, found)
			if test.want == 0 {
				assert.Nil(t, match)
				return
			}
			require.NotNil(t, match)
			assert.Equal(t, test.want, match.ID)
		})
	}
}

func TestSearchTerms(t *testing.T) {
	assert.Equal(t, []string{"Dead Space"}, igdb.Query{Name: "Dead Space (2008)"}.SearchTerms())
	assert.Equal(t, []string{"Mass Effect 2"}, igdb.Query{Name: "Mass Effect 2 (Legendary Edition)"}.SearchTerms())
	assert.Equal(t, []string{"Resident Evil 4"}, igdb.Query{Name: "Resident Evil 4 Remake"}.SearchTerms())
	assert.Equal(t, []string{"Unreal Tournament 2004", "Unreal Tournament"}, igdb.Query{Name: "Unreal Tournament 2004"}.SearchTerms())
	assert.Equal(t, []string{"Final Fantasy 10", "Final Fantasy X"}, igdb.Query{Name: "Final Fantasy 10"}.SearchTerms())
	assert.Equal(t, []string{"9 Kings"}, igdb.Query{Name: "9Kings"}.SearchTerms())
	assert.Equal(t, []string{"Control - The Foundation", "The Foundation"},
		igdb.Query{Name: "Control - The Foundation", IsDLC: true}.SearchTerms())
}
