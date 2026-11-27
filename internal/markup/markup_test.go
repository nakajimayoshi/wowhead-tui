package markup

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestDeepNestingNarrowWidthDoesNotPanic(t *testing.T) {
	src := strings.Repeat("[quote=Blizzard][ul][li][box-highlight name=x]", 15) + "[hr][table][tr][td]a[/td][/tr][/table][code]x[/code]" +
		strings.Repeat("[/box-highlight][/li][/ul][/quote]", 15)
	for _, w := range []int{1, 20, 40} {
		out, _ := Render(src, w, nil, Options{})
		if out == "" {
			t.Errorf("width %d: empty output", w)
		}
	}
}

func TestEntitiesAndRefs(t *testing.T) {
	res := func(key string) (Entity, bool) {
		if key == "item/19019" {
			return Entity{Name: "Thunderfury", Quality: 5}, true
		}
		return Entity{}, false
	}
	out, refs := Render("Get [item=19019] and [battle-pet=251821][npc=5]", 80, res, Options{})
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "[Thunderfury]") {
		t.Errorf("entity not resolved: %q", plain)
	}
	if !strings.Contains(plain, "‹battle pet 251821› ‹npc 5›") {
		t.Errorf("unresolved entities not shown/spaced: %q", plain)
	}
	want := []string{"item/19019", "npc/251821", "npc/5"}
	if strings.Join(refs, ",") != strings.Join(want, ",") {
		t.Errorf("refs = %v, want %v", refs, want)
	}
}

func TestLiteralBracketsAndUnknownPairedTags(t *testing.T) {
	out, _ := Render("[UPDATED] news [grid][b]bold[/b][/grid] [/item]", 80, nil, Options{})
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "[UPDATED] news") || strings.Contains(plain, "grid") || strings.Contains(plain, "[/item]") {
		t.Errorf("unexpected rendering: %q", plain)
	}
}

func TestLinksBecomeFootnotes(t *testing.T) {
	out, _ := Render("see [url=https://example.com/a]here[/url] and [url=/item=1]item[/url]", 80, nil, Options{})
	plain := ansi.Strip(out)
	for _, s := range []string{"here[1]", "item[2]", "[1] https://example.com/a", "[2] https://www.wowhead.com/item=1"} {
		if !strings.Contains(plain, s) {
			t.Errorf("missing %q in %q", s, plain)
		}
	}
}

func TestHostileNestingStaysBounded(t *testing.T) {
	src := strings.Repeat("[quote][box-highlight name=x][ul][li]", 200) + "deep" + strings.Repeat("[/li][/ul][/box-highlight][/quote]", 200) +
		strings.Repeat("[b]", 100000) + "x"
	out, _ := Render(src, 100, nil, Options{})
	if n := strings.Count(out, "\n"); n > 2000 {
		t.Errorf("output exploded to %d lines", n)
	}
	if !strings.Contains(ansi.Strip(out), "deep") {
		t.Error("deep content lost")
	}
}
