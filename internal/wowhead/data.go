package wowhead

type Group struct {
	Label    string
	ID       int
	Children []Group
}

func (g Group) Leaf() bool { return len(g.Children) == 0 }

func (g Group) IDs() []int {
	if g.Leaf() {
		return []int{g.ID}
	}
	var out []int
	for _, c := range g.Children {
		out = append(out, c.IDs()...)
	}
	return out
}

var FilterGroups = []Group{
	{Label: "All WoW news", Children: []Group{
		{Label: "WoW", ID: 20},
		{Label: "Retail WoW", Children: []Group{
			{Label: "Live", ID: 1},
			{Label: "PTR", ID: 2},
			{Label: "Beta", ID: 3},
		}},
		{Label: "Classic Series", Children: []Group{
			{Label: "Forever", ID: 24},
			{Label: "Classic", ID: 8},
			{Label: "Seasonal", ID: 23},
			{Label: "TBC", ID: 10},
			{Label: "Wrath", ID: 17},
			{Label: "Cata", ID: 21},
			{Label: "Mists", ID: 22},
		}},
	}},
	{Label: "Other Blizzard Games", Children: []Group{
		{Label: "All Diablo news", Children: []Group{
			{Label: "Diablo", ID: 6},
			{Label: "Diablo II", ID: 14},
			{Label: "Immortal", ID: 15},
			{Label: "Diablo IV", ID: 16},
		}},
		{Label: "Overwatch", ID: 7},
		{Label: "Warcraft III", ID: 9},
		{Label: "Hearthstone", ID: 11},
		{Label: "HotS", ID: 12},
		{Label: "StarCraft", ID: 13},
		{Label: "Rumble", ID: 18},
	}},
	{Label: "Other", Children: []Group{
		{Label: "Blizzard", ID: 4},
		{Label: "Wowhead", ID: 5},
	}},
}

func AllTypeIDs() []int {
	var out []int
	for _, g := range FilterGroups {
		out = append(out, g.IDs()...)
	}
	return out
}

var ContentTags = []Tag{
	{16, "Blue Post"},
	{319, "Blizzard Announcement"},
	{125, "Maintenance"},
	{28, "Datamine"},
	{312, "Hotfix"},
	{20, "Cinematics"},
	{38, "Editorial"},
	{22, "Class Editorials"},
	{119, "Weekly Rankings"},
	{320, "Guide Highlights"},
	{318, "How-To"},
	{324, "General Information"},
	{71, "Lore"},
	{86, "Player Housing"},
	{326, "Other Regions"},
	{134, "Addons and Tools"},
	{26, "Community Highlights"},
	{66, "Interview"},
	{70, "Liveblog"},
	{327, "Race to World First"},
	{123, "Merch"},
	{322, "Newsletter"},
	{102, "Site Update"},
	{325, "Sponsored"},
	{321, "Sweepstakes & Giveaways"},
}
