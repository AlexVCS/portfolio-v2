package concepts

import (
	"fmt"

	"github.com/DonaldMurillo/gofastr/core/render"

	"github.com/AlexVCS/portfolio-v2/content"
)

func renderStickerDesk(p content.Portfolio, concept Concept) render.HTML {
	projects := make([]render.HTML, 0, len(p.Projects))
	for i, project := range p.Projects {
		projects = append(projects,
			tag("article", map[string]string{"class": fmt.Sprintf("sd-project sd-project--%d", i+1)},
				tag("span", map[string]string{"class": "sd-tape", "aria-hidden": "true"}),
				tag("p", map[string]string{"class": "sd-project__number"}, text(fmt.Sprintf("PROJECT %d", i+1))),
				tag("div", map[string]string{"class": "sd-project__image"}, image(project.Screenshot, "", "lazy")),
				tag("h3", nil, text(project.Name)),
				techList(project, "sd-project__tech", true),
				projectActions(project, "sd-project__actions"),
			),
		)
	}

	return tag("div", map[string]string{"class": "concept concept--sticker", "data-concept": concept.Slug},
		reviewSwitcher(concept),
		tag("header", map[string]string{"class": "sd-header"},
			tag("a", map[string]string{"href": "#top", "class": "sd-logo"}, text("ALEX!")),
			tag("nav", map[string]string{"aria-label": "Portfolio sections"},
				tag("a", map[string]string{"href": "#work"}, text("MY STUFF")),
				tag("a", map[string]string{"href": "#contact"}, text("SAY HI")),
			),
		),
		tag("div", map[string]string{"id": "top", "class": "concept-body"},
			tag("section", map[string]string{"class": "sd-hero"},
				tag("div", map[string]string{"class": "sd-burst", "aria-hidden": "true"}, text("HELLO!")),
				tag("div", map[string]string{"class": "sd-portrait"},
					tag("span", map[string]string{"class": "sd-tape sd-tape--portrait", "aria-hidden": "true"}),
					image(p.Headshot, "", "eager"),
					tag("p", nil, text("YES, THAT'S ME ↑")),
				),
				tag("div", map[string]string{"class": "sd-hero__copy"},
					tag("p", map[string]string{"class": "sd-kicker"}, text("BONJOUR! I'M")),
					tag("h1", nil, text("Alex Curtis-Slep")),
					tag("p", map[string]string{"class": "sd-intro"}, text(p.Introduction)),
					tag("div", map[string]string{"class": "sd-stamp"}, text("SOFTWARE"), render.VoidTag("br", nil), text("ENGINEER")),
					socialLinks(p, "sd-socials"),
				),
				tag("p", map[string]string{"class": "sd-doodle", "aria-hidden": "true"}, text("↘ cool projects below")),
			),
			tag("section", map[string]string{"class": "sd-work", "id": "work", "aria-labelledby": "sd-work-title"},
				tag("header", map[string]string{"class": "sd-section-head"},
					tag("span", map[string]string{"aria-hidden": "true"}, text("★")),
					tag("h2", map[string]string{"id": "sd-work-title"}, text("THINGS I'VE MADE")),
					tag("span", map[string]string{"aria-hidden": "true"}, text("★")),
				),
				tag("div", map[string]string{"class": "sd-projects"}, projects...),
			),
			tag("section", map[string]string{"class": "sd-contact", "id": "contact"},
				tag("div", map[string]string{"class": "sd-contact__note"},
					tag("p", nil, text("LET'S MAKE SOMETHING")),
					tag("h2", nil, text("GOOD + USEFUL")),
					emailControl(p, "sd-email", "sd-email"),
				),
			),
		),
		standardFooter(p, "sd-footer"),
	)
}
