package concepts

import (
	"fmt"

	"github.com/DonaldMurillo/gofastr/core/render"

	"github.com/AlexVCS/portfolio-v2/content"
)

func renderNightSignal(p content.Portfolio, concept Concept) render.HTML {
	projects := make([]render.HTML, 0, len(p.Projects))
	for i, project := range p.Projects {
		projects = append(projects,
			tag("article", map[string]string{"class": "ns-project"},
				tag("div", map[string]string{"class": "ns-project__topline"},
					tag("span", nil, text(fmt.Sprintf("SIGNAL_0%d", i+1))),
					tag("span", map[string]string{"class": "ns-live-dot"}, text("ONLINE")),
				),
				tag("div", map[string]string{"class": "ns-project__screen"},
					tag("div", map[string]string{"class": "ns-screen-chrome", "aria-hidden": "true"},
						tag("span", nil), tag("span", nil), tag("span", nil)),
					image(project.Screenshot, "", "lazy"),
				),
				tag("div", map[string]string{"class": "ns-project__info"},
					tag("h3", nil, text(project.Name)),
					techList(project, "ns-project__tech", false),
					projectActions(project, "ns-project__actions"),
				),
			),
		)
	}

	return tag("div", map[string]string{"class": "concept concept--night", "data-concept": concept.Slug},
		reviewSwitcher(concept),
		tag("header", map[string]string{"class": "ns-header"},
			tag("a", map[string]string{"href": "#top", "class": "ns-logo"},
				tag("span", map[string]string{"aria-hidden": "true"}, text("◉")), text(" ACS / NODE 01")),
			tag("p", nil, text("STATUS: AVAILABLE FOR THE NEXT SIGNAL")),
			tag("nav", map[string]string{"aria-label": "Portfolio sections"},
				tag("a", map[string]string{"href": "#work"}, text("[ WORK ]")),
				tag("a", map[string]string{"href": "#contact"}, text("[ CONTACT ]")),
			),
		),
		tag("div", map[string]string{"id": "top", "class": "concept-body"},
			tag("section", map[string]string{"class": "ns-hero"},
				tag("div", map[string]string{"class": "ns-hero__copy"},
					tag("p", map[string]string{"class": "ns-kicker"}, text("TRANSMISSION / PORTFOLIO_V2")),
					tag("h1", nil,
						tag("span", nil, text("Bonjour!")),
						text(" I'm Alex"), render.VoidTag("br", nil), text("Curtis-Slep."),
					),
					tag("p", map[string]string{"class": "ns-intro"}, text(p.Introduction)),
					tag("div", map[string]string{"class": "ns-command-row"},
						tag("a", map[string]string{"href": "#work", "class": "ns-primary"}, text("RUN PROJECTS.EXE")),
						socialLinks(p, "ns-socials"),
					),
				),
				tag("div", map[string]string{"class": "ns-portrait-panel"},
					tag("div", map[string]string{"class": "ns-portrait-panel__labels"},
						tag("span", nil, text("SUBJECT / ACS")),
						tag("span", nil, text("SYNC / 100%")),
					),
					image(p.Headshot, "", "eager"),
					tag("span", map[string]string{"class": "ns-scanline", "aria-hidden": "true"}),
				),
			),
			tag("section", map[string]string{"class": "ns-work", "id": "work", "aria-labelledby": "ns-work-title"},
				tag("header", map[string]string{"class": "ns-section-head"},
					tag("p", nil, text("/ARCHIVE/SELECTED_WORK")),
					tag("h2", map[string]string{"id": "ns-work-title"}, text("Three active builds.")),
				),
				tag("div", map[string]string{"class": "ns-project-grid"}, projects...),
			),
			tag("section", map[string]string{"class": "ns-contact", "id": "contact"},
				tag("div", nil,
					tag("p", nil, text("OPEN_CHANNEL")),
					tag("h2", nil, text("Send a signal.")),
				),
				emailControl(p, "ns-email", "ns-email"),
			),
		),
		standardFooter(p, "ns-footer"),
	)
}
