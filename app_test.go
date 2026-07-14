package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlexVCS/portfolio-v2/concepts"
	"github.com/AlexVCS/portfolio-v2/content"
)

func serve(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	application := setupApp()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, nil)
	request.Host = "localhost:8080"
	application.Router().ServeHTTP(recorder, request)
	return recorder
}

func TestReviewAndConceptRoutes(t *testing.T) {
	review := serve(t, http.MethodGet, "/")
	if review.Code != http.StatusOK {
		t.Fatalf("review index returned %d", review.Code)
	}
	for _, concept := range concepts.All() {
		if !strings.Contains(review.Body.String(), concept.Name) {
			t.Errorf("review index does not mention %q", concept.Name)
		}
		path := "/concept/" + concept.Slug
		response := serve(t, http.MethodGet, path)
		if response.Code != http.StatusOK {
			t.Errorf("GET %s returned %d", path, response.Code)
		}
		body := response.Body.String()
		if !strings.Contains(body, `data-concept="`+concept.Slug+`"`) {
			t.Errorf("%s is missing its concept marker", path)
		}
		if strings.Count(body, "<main") != 1 {
			t.Errorf("%s should contain exactly one main landmark", path)
		}
		if !strings.Contains(body, `content="noindex,nofollow"`) {
			t.Errorf("%s is missing review noindex metadata", path)
		}
	}
}

func TestEveryConceptUsesTheSharedPortfolioContent(t *testing.T) {
	portfolio := content.Default()
	for _, concept := range concepts.All() {
		path := "/concept/" + concept.Slug
		body := serve(t, http.MethodGet, path).Body.String()
		for _, required := range []string{
			portfolio.Name,
			"software engineer",
			portfolio.Email,
			portfolio.ResumeURL,
		} {
			if !strings.Contains(body, required) {
				t.Errorf("%s is missing shared content %q", path, required)
			}
		}
		for _, social := range portfolio.SocialLinks {
			if !strings.Contains(body, social.URL) {
				t.Errorf("%s is missing %s social URL", path, social.Label)
			}
		}
		for _, project := range portfolio.Projects {
			for _, required := range []string{project.Name, project.LiveURL, project.GitHubURL, project.Screenshot.Src} {
				if !strings.Contains(body, required) {
					t.Errorf("%s is missing project content %q", path, required)
				}
			}
			for _, technology := range project.Technologies {
				if !strings.Contains(body, technology.Name) {
					t.Errorf("%s is missing technology %q", path, technology.Name)
				}
			}
		}
	}
}

func TestExternalLinksAreHardenedAndEmailCopyIsAccessible(t *testing.T) {
	for _, concept := range concepts.All() {
		body := serve(t, http.MethodGet, "/concept/"+concept.Slug).Body.String()
		if strings.Count(body, `target="_blank"`) != strings.Count(body, `rel="noopener noreferrer"`) {
			t.Errorf("%s has an external target without the expected rel", concept.Slug)
		}
		for _, required := range []string{
			`data-fui-copy-text-from=`,
			`data-fui-copy-status`,
			`Email copied`,
		} {
			if !strings.Contains(body, required) {
				t.Errorf("%s email control is missing %q", concept.Slug, required)
			}
		}
	}
}

func TestEmbeddedAssetsAndFrameworkSurfaces(t *testing.T) {
	cases := []struct {
		path        string
		contentType string
	}{
		{"/images/headshot.webp", "image/webp"},
		{"/images/mango-ent.webp", "image/webp"},
		{"/fonts/fraunces.woff2", "font/woff2"},
		{"/__gofastr/app.css", "text/css"},
		{"/__gofastr/runtime.js", "javascript"},
	}
	for _, tc := range cases {
		response := serve(t, http.MethodGet, tc.path)
		if response.Code != http.StatusOK {
			t.Errorf("GET %s returned %d", tc.path, response.Code)
			continue
		}
		if got := response.Header().Get("Content-Type"); !strings.Contains(got, tc.contentType) {
			t.Errorf("GET %s content type %q does not contain %q", tc.path, got, tc.contentType)
		}
	}

	robots := serve(t, http.MethodGet, "/robots.txt")
	if robots.Code != http.StatusOK || !strings.Contains(robots.Body.String(), "Disallow: /") {
		t.Errorf("robots.txt does not disallow the review deployment: %d %q", robots.Code, robots.Body.String())
	}

}

func TestNotFoundScreen(t *testing.T) {
	response := serve(t, http.MethodGet, "/not-a-concept")
	if response.Code != http.StatusNotFound {
		t.Fatalf("unknown route returned %d, want 404", response.Code)
	}
	if !strings.Contains(response.Body.String(), "Off the moodboard") {
		t.Error("unknown route did not render the review 404")
	}
}

func TestListenAddress(t *testing.T) {
	cases := map[string]string{"": ":8080", "10000": ":10000", ":9000": ":9000", " 8081 ": ":8081"}
	for input, want := range cases {
		if got := listenAddress(input); got != want {
			t.Errorf("listenAddress(%q) = %q, want %q", input, got, want)
		}
	}
}
