package content

// Image describes an image bundled with the portfolio.
type Image struct {
	Src    string
	Alt    string
	Width  int
	Height int
}

// SocialLink is one of Alex's public profiles.
type SocialLink struct {
	Label string
	Short string
	URL   string
}

// Technology is a technology attached to a project.
type Technology struct {
	Name string
	Icon string
}

// Project is a portfolio project with live and source links.
type Project struct {
	Name         string
	Screenshot   Image
	LiveURL      string
	GitHubURL    string
	Technologies []Technology
}

// Portfolio is the single content source rendered by every concept.
type Portfolio struct {
	Name           string
	Greeting       string
	Introduction   string
	Email          string
	ResumeURL      string
	Headshot       Image
	OpenGraphImage string
	SocialLinks    []SocialLink
	Projects       []Project
}

// Default returns the verified content from alexcurtisslep.com.
func Default() Portfolio {
	return Portfolio{
		Name:         "Alex Curtis-Slep",
		Greeting:     "Bonjour! I'm Alex Curtis-Slep.",
		Introduction: "I'm a software engineer, who leverages React, TypeScript, JavaScript, Next.js, and more to create amazing apps.",
		Email:        "dev@alexcurtisslep.com",
		ResumeURL:    "https://drive.google.com/file/d/1aIQlUmKY_ZPXYKJInIOsd-i2YTi1XGmC/view?usp=sharing",
		Headshot: Image{
			Src:    "/images/headshot.webp",
			Alt:    "Alex Curtis-Slep headshot",
			Width:  800,
			Height: 1200,
		},
		OpenGraphImage: "/images/og-image.jpg",
		SocialLinks: []SocialLink{
			{Label: "X", Short: "X", URL: "https://x.com/AlexCurtisSlep"},
			{Label: "Bluesky", Short: "BS", URL: "https://bsky.app/profile/alexcurtisslep.bsky.social"},
			{Label: "GitHub", Short: "GH", URL: "https://github.com/alexvcs"},
			{Label: "LinkedIn", Short: "IN", URL: "https://www.linkedin.com/in/alexcurtisslep/"},
		},
		Projects: []Project{
			{
				Name:       "Mango Entertainment",
				Screenshot: Image{Src: "/images/mango-ent.webp", Alt: "Mango Entertainment screenshot", Width: 800, Height: 1732},
				LiveURL:    "https://mango-entertainment.vercel.app/",
				GitHubURL:  "https://github.com/Mango-Entertainment/mango-entertainment",
				Technologies: []Technology{
					{Name: "Next.js", Icon: "/images/icons8-nextjs.svg"},
					{Name: "React", Icon: "/images/icons8-react.svg"},
					{Name: "TypeScript", Icon: "/images/icons8-typescript.svg"},
					{Name: "PostgreSQL", Icon: "/images/icons8-postgresql.svg"},
				},
			},
			{
				Name:       "NBA Draft Hub",
				Screenshot: Image{Src: "/images/draft-hub.webp", Alt: "NBA Draft Hub screenshot", Width: 800, Height: 1732},
				LiveURL:    "https://nbadrafthub25.netlify.app/",
				GitHubURL:  "https://github.com/AlexVCS/draft-hub",
				Technologies: []Technology{
					{Name: "React", Icon: "/images/icons8-react.svg"},
					{Name: "TypeScript", Icon: "/images/icons8-typescript.svg"},
					{Name: "Material UI", Icon: "/images/MaterialUI-Dark.svg"},
				},
			},
			{
				Name:       "Credit Card App",
				Screenshot: Image{Src: "/images/ccard-2.webp", Alt: "Credit card form screenshot", Width: 800, Height: 1732},
				LiveURL:    "https://main--mango-grammerjam-p3c.netlify.app/",
				GitHubURL:  "https://github.com/Mango-Entertainment/project3D/tree/cb463d22daaa66ffac2b1da8d565a0c0e4eca405",
				Technologies: []Technology{
					{Name: "React", Icon: "/images/icons8-react.svg"},
					{Name: "CSS3", Icon: "/images/icons8-css3.svg"},
					{Name: "Node.js", Icon: "/images/icons8-nodejs.svg"},
				},
			},
		},
	}
}
