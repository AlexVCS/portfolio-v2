package concepts

import (
	"fmt"

	"github.com/DonaldMurillo/gofastr/core-ui/app"
	"github.com/DonaldMurillo/gofastr/core/render"
	"github.com/DonaldMurillo/gofastr/framework/uihost"

	"github.com/AlexVCS/portfolio-v2/content"
)

// Concept describes one complete portfolio direction.
type Concept struct {
	Number      int
	Slug        string
	Name        string
	Description string
	Render      func(content.Portfolio, Concept) render.HTML
}

// All returns the concepts in review order.
func All() []Concept {
	return []Concept{
		{Number: 1, Slug: "editorial-workshop", Name: "Editorial Workshop", Description: "Warm paper, sharp ink, and a portfolio that reads like an authored engineering journal.", Render: renderEditorial},
		{Number: 2, Slug: "night-signal", Name: "Night Signal", Description: "A cinematic technical console with phosphor signals and projects framed as live transmissions.", Render: renderNightSignal},
		{Number: 3, Slug: "swiss-index", Name: "Swiss Index", Description: "A disciplined typographic system built for immediate scanning and hard-edged clarity.", Render: renderSwissIndex},
		{Number: 4, Slug: "sticker-desk", Name: "Sticker Desk", Description: "A tactile, bright workspace of stamps, tape, cards, and playful product energy.", Render: renderStickerDesk},
		{Number: 5, Slug: "soft-industrial", Name: "Soft Industrial", Description: "Calm engineering craft expressed through measured lines, material panels, and quiet motion.", Render: renderSoftIndustrial},
	}
}

// Screen renders one selected design direction.
type Screen struct {
	Portfolio content.Portfolio
	Concept   Concept
}

func (s *Screen) Render() render.HTML { return s.Concept.Render(s.Portfolio, s.Concept) }
func (s *Screen) ScreenTitle() string {
	return fmt.Sprintf("%s — Alex Curtis-Slep portfolio review", s.Concept.Name)
}
func (s *Screen) ScreenDescription() string  { return s.Concept.Description }
func (s *Screen) ScreenType() app.ScreenType { return app.ScreenPage }
func (s *Screen) ScreenSEO() uihost.SEO {
	return uihost.SEO{Robots: "noindex,nofollow"}
}

// CSS returns the full design-review stylesheet.
func CSS() string {
	return baseCSS + reviewCSS + editorialCSS + nightCSS + swissCSS + stickerCSS + industrialCSS
}
