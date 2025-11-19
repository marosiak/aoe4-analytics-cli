package aoe4world

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

type ScrappingConfig struct {
	Aoe4WorldSessionCookie     string
	ClassWhichDeterminesWhoWon string
}

type Aoe4World struct {
	ScrappingConfig ScrappingConfig
}

func DefaultConfig() *ScrappingConfig {
	return &ScrappingConfig{
		ClassWhichDeterminesWhoWon: "text-green-500",
	}
}
func New(config *ScrappingConfig) *Aoe4World {
	if config == nil {
		config = DefaultConfig()
	}
	return &Aoe4World{ScrappingConfig: *config}
}

type Player struct {
	Name string
}
type MatchResult struct {
	Winner Player
	Loser  Player
}

type MatchResults []MatchResult

var ErrInvalidProfileUrl = fmt.Errorf("invalid profile URL")

// TODO: God forgive me for this mess, a lot of room for refactor
func (a *Aoe4World) GetMatchResults(profileUrl string, skipCookie bool) (MatchResults, error) {
	if a.ScrappingConfig.Aoe4WorldSessionCookie == "" {
		if skipCookie {
			slog.Warn("aoe4world session cookie is not set, some data may be missing!")
		} else {
			return nil, fmt.Errorf("aoe4world session cookie is required")
		}
	}

	targetUrl, err := url.Parse(profileUrl)
	if err != nil {
		return nil, err
	}

	if !strings.Contains(targetUrl.Host, "aoe4world.com") {
		return nil, ErrInvalidProfileUrl
	}

	allPagesScanned := false
	var results MatchResults

	for i := 1; !allPagesScanned; i++ {
		q := targetUrl.Query()
		q.Set("page", fmt.Sprintf("%d", i))
		targetUrl.RawQuery = q.Encode()

		c := colly.NewCollector(
			colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.3"),
		)
		err := c.SetCookies(targetUrl.String(), []*http.Cookie{
			{
				Name:  "_aoe4world_session",
				Value: a.ScrappingConfig.Aoe4WorldSessionCookie,
			},
		})
		if err != nil {
			return nil, err
		}
		var winner, loser Player

		c.OnHTML("div[role=table]", func(e *colly.HTMLElement) {
			e.DOM.Children().Each(func(i int, s *goquery.Selection) {
				if role, exists := s.Attr("role"); exists && role == "rowgroup" {
					s.Children().Each(func(j int, row *goquery.Selection) {
						if j == 0 {
							return
						}

						row.Find("div[role='cell']").Each(func(k int, cell *goquery.Selection) {
							if cell.AttrOr("aria-label", "") == "Team" {
								teamHref := cell.Find("a")
								if teamHref.HasClass(a.ScrappingConfig.ClassWhichDeterminesWhoWon) {
									winner = Player{Name: teamHref.Text()}
								} else {
									loser = Player{Name: teamHref.Text()}
								}
							}
							if cell.AttrOr("aria-label", "") == "Opponent Team" {
								enemyHref := cell.Find("a")
								if enemyHref.HasClass(a.ScrappingConfig.ClassWhichDeterminesWhoWon) {
									winner = Player{Name: enemyHref.Text()}
								} else {
									loser = Player{Name: enemyHref.Text()}
								}
							}

						})
						results = append(results, MatchResult{
							Winner: winner,
							Loser:  loser,
						})

					})
				}
			})
		})
		c.OnError(func(_ *colly.Response, err error) {
			allPagesScanned = true
		})

		err = c.Visit(targetUrl.String())
		if err != nil {
			allPagesScanned = true
		}

	}
	return results, nil
}
