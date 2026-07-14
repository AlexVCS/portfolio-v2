package concepts

import (
	"fmt"

	"github.com/DonaldMurillo/gofastr/core/render"

	"github.com/AlexVCS/portfolio-v2/content"
)

func renderSoftIndustrial(p content.Portfolio, concept Concept) render.HTML {
	projects := make([]render.HTML, 0, len(p.Projects))
	for i, project := range p.Projects {
		projects = append(projects,
			tag("article", map[string]string{"class": "in-project"},
				tag("div", map[string]string{"class": "in-project__measure", "aria-hidden": "true"},
					tag("span", nil, text(fmt.Sprintf("UNIT 0%d", i+1))),
					tag("span", nil, text("240—640 PX")),
				),
				tag("div", map[string]string{"class": "in-project__visual"}, image(project.Screenshot, "", "lazy")),
				tag("div", map[string]string{"class": "in-project__copy"},
					tag("h3", nil, text(project.Name)),
					techList(project, "in-project__tech", false),
					projectActions(project, "in-project__actions"),
				),
			),
		)
	}

	return tag("div", map[string]string{"class": "concept concept--industrial", "data-concept": concept.Slug},
		reviewSwitcher(concept),
		tag("header", map[string]string{"class": "in-header"},
			tag("a", map[string]string{"href": "#top", "class": "in-brand"},
				tag("span", map[string]string{"aria-hidden": "true"}, text("A—CS")),
				tag("span", nil, text("Alex Curtis-Slep")),
			),
			tag("p", nil, text("Software engineer / East Coast")),
			tag("nav", map[string]string{"aria-label": "Portfolio sections"},
				tag("a", map[string]string{"href": "#work"}, text("Projects")),
				tag("a", map[string]string{"href": "#contact"}, text("Contact")),
			),
		),
		tag("div", map[string]string{"id": "top", "class": "concept-body"},
			tag("section", map[string]string{"class": "in-hero"},
				tag("div", map[string]string{"class": "in-hero__copy"},
					tag("p", map[string]string{"class": "in-kicker"}, text("PROFILE / 001")),
					tag("h1", nil, text("Bonjour! I'm"), render.VoidTag("br", nil), tag("em", nil, text("Alex Curtis-Slep."))),
					tag("p", map[string]string{"class": "in-intro"}, text(p.Introduction)),
					tag("div", map[string]string{"class": "in-hero__actions"},
						tag("a", map[string]string{"href": "#work", "class": "in-primary"}, text("Inspect projects ↓")),
						socialLinks(p, "in-socials"),
					),
				),
				tag("figure", map[string]string{"class": "in-portrait"},
					tag("div", map[string]string{"class": "in-portrait__frame"}, image(p.Headshot, "", "eager")),
					tag("figcaption", nil,
						tag("span", nil, text("PORTRAIT / ACS")),
						tag("span", nil, text("RATIO 2:3")),
					),
				),
				tag("div", map[string]string{"class": "in-spec", "aria-label": "Core technologies"},
					tag("span", nil, text("REACT")),
					tag("span", nil, text("TYPESCRIPT")),
					tag("span", nil, text("NEXT.JS")),
					tag("span", nil, text("JAVASCRIPT")),
				),
			),
			tag("section", map[string]string{"class": "in-work", "id": "work", "aria-labelledby": "in-work-title"},
				tag("header", map[string]string{"class": "in-section-head"},
					tag("p", nil, text("ASSEMBLY / SELECTED WORK")),
					tag("h2", map[string]string{"id": "in-work-title"}, text("Products, measured by use.")),
					tag("p", nil, text("Three web applications built across entertainment, sports, and interactive product flows.")),
				),
				tag("div", map[string]string{"class": "in-projects"}, projects...),
			),
			tag("section", map[string]string{"class": "in-contact", "id": "contact"},
				tag("p", nil, text("CHANNEL / OPEN")),
				tag("h2", nil, text("Start with a useful problem.")),
				emailControl(p, "in-email", "in-email"),
			),
		),
		standardFooter(p, "in-footer"),
	)
}
