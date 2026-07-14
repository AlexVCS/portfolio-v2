package concepts

import (
	"fmt"
	"strconv"

	"github.com/DonaldMurillo/gofastr/core/render"
	"github.com/DonaldMurillo/gofastr/framework/ui"

	"github.com/AlexVCS/portfolio-v2/content"
)

func tag(name string, attrs map[string]string, children ...render.HTML) render.HTML {
	return render.Tag(name, attrs, children...)
}

func text(value string) render.HTML { return render.Text(value) }

func image(img content.Image, class, loading string) render.HTML {
	attrs := map[string]string{
		"src":    img.Src,
		"alt":    img.Alt,
		"width":  strconv.Itoa(img.Width),
		"height": strconv.Itoa(img.Height),
	}
	if class != "" {
		attrs["class"] = class
	}
	if loading != "" {
		attrs["loading"] = loading
	}
	if loading == "eager" {
		attrs["fetchpriority"] = "high"
	}
	return render.VoidTag("img", attrs)
}

func externalLink(href, class, label string, children ...render.HTML) render.HTML {
	attrs := map[string]string{
		"href":   href,
		"target": "_blank",
		"rel":    "noopener noreferrer",
	}
	if class != "" {
		attrs["class"] = class
	}
	if label != "" {
		attrs["aria-label"] = label
	}
	return tag("a", attrs, children...)
}

func socialLinks(p content.Portfolio, class string) render.HTML {
	links := make([]render.HTML, 0, len(p.SocialLinks))
	for _, social := range p.SocialLinks {
		links = append(links, externalLink(social.URL, "social-link", social.Label+" profile",
			tag("span", map[string]string{"class": "social-short", "aria-hidden": "true"}, text(social.Short)),
			tag("span", map[string]string{"class": "social-label"}, text(social.Label)),
		))
	}
	return tag("nav", map[string]string{"class": class + " social-list", "aria-label": "Social links"}, links...)
}

func emailControl(p content.Portfolio, id, class string) render.HTML {
	return tag("div", map[string]string{"class": class + " email-control"},
		tag("span", map[string]string{"id": id, "class": "email-value"}, text(p.Email)),
		ui.CopyButton(ui.CopyButtonConfig{
			Target:       "#" + id,
			Label:        "Copy email",
			CopiedLabel:  "Copied",
			AnnounceText: "Email copied",
			Class:        "email-copy",
		}),
	)
}

func techList(project content.Project, class string, withIcons bool) render.HTML {
	items := make([]render.HTML, 0, len(project.Technologies))
	for _, tech := range project.Technologies {
		children := []render.HTML{}
		if withIcons {
			children = append(children, render.VoidTag("img", map[string]string{
				"src": tech.Icon, "alt": "", "aria-hidden": "true", "width": "24", "height": "24", "loading": "lazy",
			}))
		}
		children = append(children, text(tech.Name))
		items = append(items, tag("li", nil, children...))
	}
	return tag("ul", map[string]string{"class": class + " tech-list", "aria-label": "Technologies used"}, items...)
}

func projectActions(project content.Project, class string) render.HTML {
	return tag("div", map[string]string{"class": class + " project-actions"},
		externalLink(project.LiveURL, "project-link project-link--live", "Open "+project.Name+" live site",
			text("Live site"), tag("span", map[string]string{"aria-hidden": "true"}, text("↗"))),
		externalLink(project.GitHubURL, "project-link project-link--code", "Open "+project.Name+" source code on GitHub",
			text("GitHub"), tag("span", map[string]string{"aria-hidden": "true"}, text("↗"))),
	)
}

func reviewSwitcher(active Concept) render.HTML {
	concepts := All()
	items := make([]render.HTML, 0, len(concepts))
	for _, item := range concepts {
		attrs := map[string]string{
			"href":       "/concept/" + item.Slug,
			"class":      "review-switcher__concept",
			"aria-label": fmt.Sprintf("Concept %d: %s", item.Number, item.Name),
			"title":      item.Name,
		}
		if item.Slug == active.Slug {
			attrs["aria-current"] = "page"
		}
		items = append(items, tag("a", attrs, text(strconv.Itoa(item.Number))))
	}
	return tag("nav", map[string]string{"class": "review-switcher", "aria-label": "Design review navigation"},
		tag("a", map[string]string{"href": "/", "class": "review-switcher__all"},
			tag("span", map[string]string{"aria-hidden": "true"}, text("←")), text(" All concepts")),
		tag("div", map[string]string{"class": "review-switcher__current"},
			tag("span", map[string]string{"class": "review-switcher__eyebrow"}, text("Reviewing")),
			tag("strong", nil, text(fmt.Sprintf("%02d / %s", active.Number, active.Name))),
		),
		tag("div", map[string]string{"class": "review-switcher__list"}, items...),
	)
}

func standardFooter(p content.Portfolio, class string) render.HTML {
	return tag("footer", map[string]string{"class": class},
		tag("p", nil, text("© Alex Curtis-Slep. All rights reserved.")),
		externalLink(p.ResumeURL, "resume-link", "View Alex Curtis-Slep's résumé", text("View my résumé"), tag("span", map[string]string{"aria-hidden": "true"}, text("↗"))),
	)
}
