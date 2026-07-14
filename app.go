package main

import (
	"embed"
	"io/fs"

	uiapp "github.com/DonaldMurillo/gofastr/core-ui/app"
	"github.com/DonaldMurillo/gofastr/core-ui/style"
	"github.com/DonaldMurillo/gofastr/framework"
	"github.com/DonaldMurillo/gofastr/framework/uihost"

	"github.com/AlexVCS/portfolio-v2/concepts"
	"github.com/AlexVCS/portfolio-v2/content"
)

//go:embed static
var bundledStatic embed.FS

func setupApp() *framework.App {
	portfolio := content.Default()
	site := uiapp.NewApp("Alex Curtis-Slep — Portfolio v2 review")
	site.WithTheme(style.DefaultTheme())

	site.Register("/", &concepts.ReviewScreen{Portfolio: portfolio}, nil)
	for _, concept := range concepts.All() {
		concept := concept
		site.Register("/concept/"+concept.Slug, &concepts.Screen{
			Portfolio: portfolio,
			Concept:   concept,
		}, nil)
	}

	host := uihost.New(site,
		uihost.WithCustomCSS(concepts.CSS()),
		uihost.WithNotFoundScreen(&concepts.NotFoundScreen{}),
		uihost.WithFavicon("/favicon.ico"),
		uihost.WithThemeColor("#f3efe4"),
		uihost.WithDescription("Five portfolio directions for Alex Curtis-Slep, built with goFastr."),
		uihost.WithOpenGraph(uihost.OG{
			Title: "Alex Curtis-Slep — Portfolio v2 review",
			Type:  "website",
			Image: "/images/og-image.jpg",
		}),
		uihost.WithTwitterCard(uihost.TwitterCard{
			Card:  "summary_large_image",
			Title: "Alex Curtis-Slep — Portfolio v2 review",
			Image: "/images/og-image.jpg",
		}),
		uihost.WithRobots(uihost.RobotsConfig{Disallow: []string{"/"}}),
	)
	staticFS, err := fs.Sub(bundledStatic, "static")
	if err != nil {
		panic(err)
	}
	host.SetStaticFS(staticFS)

	return framework.NewUIHostApp(host,
		framework.WithConfig(framework.AppConfig{Name: "portfolio-v2"}),
	)
}
