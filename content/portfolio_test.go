package content

import "testing"

func TestDefaultPortfolioShape(t *testing.T) {
	portfolio := Default()
	if len(portfolio.Projects) != 3 {
		t.Fatalf("got %d projects, want 3", len(portfolio.Projects))
	}
	if len(portfolio.SocialLinks) != 4 {
		t.Fatalf("got %d social links, want 4", len(portfolio.SocialLinks))
	}
	for _, project := range portfolio.Projects {
		if project.Name == "" || project.LiveURL == "" || project.GitHubURL == "" || len(project.Technologies) == 0 {
			t.Errorf("incomplete project: %#v", project)
		}
	}
}
