package concepts

import (
	"fmt"
	"strconv"

	"github.com/DonaldMurillo/gofastr/core-ui/app"
	"github.com/DonaldMurillo/gofastr/core/render"
	"github.com/DonaldMurillo/gofastr/framework/uihost"

	"github.com/AlexVCS/portfolio-v2/content"
)

// ReviewScreen is the neutral index for comparing the five directions.
type ReviewScreen struct {
	Portfolio content.Portfolio
}

func (s *ReviewScreen) Render() render.HTML {
	cards := make([]render.HTML, 0, len(All()))
	for _, concept := range All() {
		cards = append(cards,
			tag("article", map[string]string{"class": "review-card review-card--" + concept.Slug},
				tag("div", map[string]string{"class": "review-card__swatch", "aria-hidden": "true"},
					tag("span", nil, text(strconv.Itoa(concept.Number)))),
				tag("div", map[string]string{"class": "review-card__body"},
					tag("p", map[string]string{"class": "review-card__number"}, text(fmt.Sprintf("Concept %02d", concept.Number))),
					tag("h2", nil, text(concept.Name)),
					tag("p", nil, text(concept.Description)),
					tag("a", map[string]string{"href": "/concept/" + concept.Slug, "class": "review-card__link"},
						text("Open concept"), tag("span", map[string]string{"aria-hidden": "true"}, text(" →"))),
				),
			),
		)
	}
	return tag("div", map[string]string{"class": "review-index"},
		tag("header", map[string]string{"class": "review-index__header"},
			tag("p", map[string]string{"class": "review-kicker"}, text("Alex Curtis-Slep / Portfolio v2")),
			tag("h1", nil, text("Five ways to tell the same story.")),
			tag("p", map[string]string{"class": "review-intro"}, text("Every direction uses the same projects, links, and copy. Only the visual voice, composition, and motion change.")),
			tag("div", map[string]string{"class": "review-note"},
				tag("span", map[string]string{"aria-hidden": "true"}, text("↳")),
				text(" Open each concept, resize it, and use the fixed review bar to move between directions."),
			),
		),
		tag("div", map[string]string{"class": "review-grid"}, cards...),
		tag("footer", map[string]string{"class": "review-index__footer"},
			tag("p", nil, text("A temporary design review built with goFastr.")),
			tag("p", nil, text("The current alexcurtisslep.com remains unchanged.")),
		),
	)
}

func (s *ReviewScreen) ScreenTitle() string { return "Portfolio v2 — design review" }
func (s *ReviewScreen) ScreenDescription() string {
	return "Five portfolio directions for Alex Curtis-Slep."
}
func (s *ReviewScreen) ScreenType() app.ScreenType { return app.ScreenPage }
func (s *ReviewScreen) ScreenSEO() uihost.SEO      { return uihost.SEO{Robots: "noindex,nofollow"} }

// NotFoundScreen keeps review navigation available on bad routes.
type NotFoundScreen struct{}

func (s *NotFoundScreen) Render() render.HTML {
	return tag("div", map[string]string{"class": "review-not-found"},
		tag("p", map[string]string{"class": "review-kicker"}, text("404 / Off the moodboard")),
		tag("h1", nil, text("That direction isn't on the wall.")),
		tag("p", nil, text("Return to the review index and choose one of the five portfolio concepts.")),
		tag("a", map[string]string{"href": "/"}, text("View all concepts →")),
	)
}
