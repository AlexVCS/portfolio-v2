package concepts

import (
	"fmt"

	"github.com/DonaldMurillo/gofastr/core/render"

	"github.com/AlexVCS/portfolio-v2/content"
)

func renderSwissIndex(p content.Portfolio, concept Concept) render.HTML {
	projects := make([]render.HTML, 0, len(p.Projects))
	for i, project := range p.Projects {
		projects = append(projects,
			tag("article", map[string]string{"class": "sw-project"},
				tag("p", map[string]string{"class": "sw-project__number"}, text(fmt.Sprintf("%02d", i+1))),
				tag("h3", nil, text(project.Name)),
				tag("div", map[string]string{"class": "sw-project__visual"}, image(project.Screenshot, "", "lazy")),
				techList(project, "sw-project__tech", false),
				projectActions(project, "sw-project__actions"),
			),
		)
	}

	return tag("div", map[string]string{"class": "concept concept--swiss", "data-concept": concept.Slug},
		reviewSwitcher(concept),
		tag("header", map[string]string{"class": "sw-header"},
			tag("a", map[string]string{"href": "#top", "class": "sw-name"}, text("ALEX CURTIS-SLEP")),
			tag("p", nil, text("SOFTWARE ENGINEER")),
			tag("nav", map[string]string{"aria-label": "Portfolio sections"},
				tag("a", map[string]string{"href": "#work"}, text("PROJECTS")),
				tag("a", map[string]string{"href": "#contact"}, text("CONTACT")),
			),
		),
		tag("div", map[string]string{"id": "top", "class": "concept-body"},
			tag("section", map[string]string{"class": "sw-hero"},
				tag("p", map[string]string{"class": "sw-hero__index"}, text("INDEX / 00")),
				tag("h1", nil,
					tag("span", nil, text("BONJOUR!")),
					text("I'M ALEX"), render.VoidTag("br", nil), text("CURTIS-SLEP."),
				),
				tag("div", map[string]string{"class": "sw-hero__portrait"}, image(p.Headshot, "", "eager")),
				tag("p", map[string]string{"class": "sw-hero__intro"}, text(p.Introduction)),
				tag("div", map[string]string{"class": "sw-hero__links"},
					socialLinks(p, "sw-socials"),
					externalLink(p.ResumeURL, "sw-resume", "View Alex Curtis-Slep's résumé", text("RÉSUMÉ ↗")),
				),
			),
			tag("section", map[string]string{"class": "sw-work", "id": "work", "aria-labelledby": "sw-work-title"},
				tag("header", map[string]string{"class": "sw-section-head"},
					tag("p", nil, text("INDEX / 01—03")),
					tag("h2", map[string]string{"id": "sw-work-title"}, text("SELECTED PROJECTS")),
				),
				tag("div", map[string]string{"class": "sw-projects"}, projects...),
			),
			tag("section", map[string]string{"class": "sw-contact", "id": "contact"},
				tag("p", nil, text("INDEX / 04")),
				tag("h2", nil, text("LET'S BUILD SOMETHING USEFUL.")),
				emailControl(p, "sw-email", "sw-email"),
			),
		),
		tag("footer", map[string]string{"class": "sw-footer"},
			tag("p", nil, text("© ALEX CURTIS-SLEP / 2026")),
			tag("p", nil, text("SET IN ARCHIVO")),
		),
	)
}
