package concepts

import (
	"fmt"

	"github.com/DonaldMurillo/gofastr/core/render"

	"github.com/AlexVCS/portfolio-v2/content"
)

func renderEditorial(p content.Portfolio, concept Concept) render.HTML {
	projects := make([]render.HTML, 0, len(p.Projects))
	for i, project := range p.Projects {
		projects = append(projects,
			tag("article", map[string]string{"class": "ed-project"},
				tag("div", map[string]string{"class": "ed-project__meta"},
					tag("span", nil, text(fmt.Sprintf("0%d", i+1))),
					tag("span", nil, text("Selected work")),
				),
				tag("a", map[string]string{"href": project.LiveURL, "target": "_blank", "rel": "noopener noreferrer", "class": "ed-project__image", "aria-label": "Open " + project.Name + " live site"},
					image(project.Screenshot, "", "lazy")),
				tag("div", map[string]string{"class": "ed-project__copy"},
					tag("p", map[string]string{"class": "ed-project__eyebrow"}, text("Built for the web / designed for use")),
					tag("h3", nil, text(project.Name)),
					techList(project, "ed-project__tech", false),
					projectActions(project, "ed-project__actions"),
				),
			),
		)
	}

	return tag("div", map[string]string{"class": "concept concept--editorial", "data-concept": concept.Slug},
		reviewSwitcher(concept),
		tag("header", map[string]string{"class": "ed-nav"},
			tag("a", map[string]string{"href": "#about", "class": "ed-mark"}, text("ACS")),
			tag("p", nil, text("Software engineer / digital maker")),
			tag("nav", map[string]string{"aria-label": "Portfolio sections"},
				tag("a", map[string]string{"href": "#work"}, text("Work")),
				tag("a", map[string]string{"href": "#contact"}, text("Contact")),
			),
		),
		tag("div", map[string]string{"class": "concept-body"},
			tag("section", map[string]string{"class": "ed-hero", "id": "about"},
				tag("div", map[string]string{"class": "ed-hero__edition"},
					tag("span", nil, text("Portfolio")),
					tag("span", nil, text("Edition 02 / 2026")),
				),
				tag("div", map[string]string{"class": "ed-hero__headline"},
					tag("p", map[string]string{"class": "ed-hello"}, text("Bonjour!")),
					tag("h1", nil, text("I'm Alex Curtis-Slep.")),
				),
				tag("figure", map[string]string{"class": "ed-portrait"},
					image(p.Headshot, "", "eager"),
					tag("figcaption", nil, text("Alex Curtis-Slep / Software Engineer")),
				),
				tag("div", map[string]string{"class": "ed-hero__intro"},
					tag("span", map[string]string{"class": "ed-dropcap", "aria-hidden": "true"}, text("A")),
					tag("p", nil, text(p.Introduction)),
					socialLinks(p, "ed-socials"),
				),
				tag("p", map[string]string{"class": "ed-margin-note"}, text("Thoughtful code. Useful products. A little personality.")),
			),
			tag("section", map[string]string{"class": "ed-work", "id": "work", "aria-labelledby": "ed-work-title"},
				tag("header", map[string]string{"class": "ed-section-heading"},
					tag("p", nil, text("01 / Selected projects")),
					tag("h2", map[string]string{"id": "ed-work-title"}, text("The work, in three chapters.")),
				),
				render.Join(projects...),
			),
			tag("section", map[string]string{"class": "ed-contact", "id": "contact"},
				tag("p", nil, text("Have a role, idea, or interesting problem?")),
				tag("h2", nil, text("Let's make something worth using.")),
				emailControl(p, "ed-email", "ed-email"),
			),
		),
		standardFooter(p, "ed-footer"),
	)
}
