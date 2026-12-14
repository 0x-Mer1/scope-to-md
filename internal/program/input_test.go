package program

import "testing"

func TestParseInputMarkdownHeading(t *testing.T) {
	for _, raw := range []string{
		"## Vinted Bug Bounty",
		"  ### Vinted Bug Bounty  ",
		"**Vinted Bug Bounty**",
		"## Vinted Bug Bounty\n",
	} {
		in, err := ParseInput(raw)
		if err != nil {
			t.Fatalf("ParseInput(%q): %v", raw, err)
		}
		if in.Text != "Vinted Bug Bounty" {
			t.Fatalf("ParseInput(%q).Text = %q, want %q", raw, in.Text, "Vinted Bug Bounty")
		}
		if in.URL != nil {
			t.Fatalf("ParseInput(%q) unexpectedly parsed a URL", raw)
		}
	}
}

func TestParseInputMarkdownLink(t *testing.T) {
	in, err := ParseInput("[Vinted](https://bugcrowd.com/engagements/vinted-uab-mbb)")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	if in.URL == nil {
		t.Fatal("expected the Markdown link target to be parsed as a URL")
	}
	if in.Code != "vinted-uab-mbb" {
		t.Fatalf("code = %q, want vinted-uab-mbb", in.Code)
	}
}

func TestParseInputURL(t *testing.T) {
	cases := []struct{ raw, code string }{
		{"https://bugcrowd.com/engagements/vinted-uab-mbb", "vinted-uab-mbb"},
		{"https://bugcrowd.com/engagements/vinted-uab-mbb/", "vinted-uab-mbb"},
		{"http://www.bugcrowd.com/engagements/vinted-uab-mbb?utm=1", "vinted-uab-mbb"},
		{"bugcrowd.com/engagements/vinted-uab-mbb", "vinted-uab-mbb"},
		{"https://bugcrowd.com/engagements/vinted-uab-mbb/announcements", "vinted-uab-mbb"},
	}
	for _, c := range cases {
		in, err := ParseInput(c.raw)
		if err != nil {
			t.Fatalf("ParseInput(%q): %v", c.raw, err)
		}
		if in.URL == nil {
			t.Fatalf("ParseInput(%q) did not parse a URL", c.raw)
		}
		if in.Code != c.code {
			t.Fatalf("ParseInput(%q).Code = %q, want %q", c.raw, in.Code, c.code)
		}
	}
}

func TestParseInputRejectsForeignHost(t *testing.T) {
	if _, err := ParseInput("https://example.com/engagements/some-program"); err == nil {
		t.Fatal("expected a non-bugcrowd.com URL to be rejected")
	}
}

func TestParseInputBareCode(t *testing.T) {
	in, err := ParseInput("vinted-uab-mbb")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	if in.Code != "vinted-uab-mbb" {
		t.Fatalf("code = %q, want vinted-uab-mbb", in.Code)
	}
}

func TestParseInputEmpty(t *testing.T) {
	for _, raw := range []string{"", "   ", "##"} {
		if _, err := ParseInput(raw); err == nil {
			t.Fatalf("ParseInput(%q) should fail", raw)
		}
	}
}

func TestSlugIsAlwaysPathSafe(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"Vinted Bug Bounty", "vinted-bug-bounty"},
		{"../../etc/passwd", "etc-passwd"},
		{"Acme / Sub: Engagement (2026)", "acme-sub-engagement-2026"},
		{"Already-Safe", "already-safe"},
	}
	for _, c := range cases {
		if got := Slugify(c.raw); got != c.want {
			t.Fatalf("Slugify(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}
