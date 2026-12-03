package gamedata

// Where monsters live, for the search: the Illusion dungeons, whose monsters
// are named after their cards and so are hard to find, and Varmunt's
// Ecosphere, whose monsters have no card (so no local name). Names are the
// LATAM client's (mapInfo); the IDs are rAthena's ILL_*, ECO_* and BIO_*
// ranges. The Ecosphere areas not on LATAM yet have no client name: they
// take the title of Gravity's ROADMAP 2027 entry and the map code.

type monsterPlace struct {
	name   Text
	ranges [][2]int
	// alias is extra search words that are not shown (what players call it).
	alias string
}

// ecoAlias: the client says "Ecosfera de Varmunt", players say Bioesfera
// (kRO's "Varmundt's Biosphere").
const ecoAlias = "ecosfera bioesfera biosfera biosphere varmunt varmund varmundt"

var monsterPlaces = []monsterPlace{
	{Text{"pt": "Ilusão do Vampiro", "es": "Ilusión vampírica", "en": "Illusion of Vampire"}, [][2]int{{3750, 3757}, {25041, 25046}}, ""},
	{Text{"pt": "Ilusão da Lua", "es": "Ilusión lunar", "en": "Illusion of Moonlight"}, [][2]int{{3758, 3765}, {25061, 25066}}, ""},
	{Text{"pt": "Ilusão do Gelo", "es": "Ilusión de hielo", "en": "Illusion of Frozen"}, [][2]int{{3792, 3796}}, ""},
	{Text{"pt": "Ilusão da Tartaruga", "es": "Ilusión de tortuga", "en": "Illusion of Turtle"}, [][2]int{{3799, 3804}, {3896, 3896}}, ""},
	{Text{"pt": "Ilusão do Ursinho", "es": "Ilusión de osito de peluche", "en": "Illusion of Teddy Bear"}, [][2]int{{20255, 20268}}, ""},
	{Text{"pt": "Ilusão de Luanda", "es": "Ilusión de Luanda", "en": "Illusion of Luanda"}, [][2]int{{20270, 20280}}, ""},
	{Text{"pt": "Ilusão do Labirinto", "es": "Ilusión del laberinto", "en": "Illusion of Labyrinth"}, [][2]int{{20520, 20533}}, ""},
	{Text{"pt": "Ilusão do Mar", "es": "Ilusión submarina", "en": "Illusion of Underwater"}, [][2]int{{20801, 20811}, {20843, 20843}, {20877, 20885}}, ""},
	{Text{"pt": "Ilusão dos Gêmeos", "es": "Ilusión de los gemelos", "en": "Illusion of Twins"}, [][2]int{{21386, 21395}, {21431, 21435}}, ""},
	// Ecosfera de Varmunt (bl_grass, bl_lava, bl_ice, bl_death): its
	// monsters take 10% of the damage, its four MVPs 1% (latamDamageTaken).
	{Text{"pt": "Ecosfera de Varmunt - Pradaria", "es": "Ecosfera de Varmunt: Pradera", "en": "Varmunt's Biosphere - Grass"}, [][2]int{{21548, 21555}, {21570, 21570}}, ecoAlias},
	{Text{"pt": "Ecosfera de Varmunt - Vulcão", "es": "Ecosfera de Varmunt: Volcán", "en": "Varmunt's Biosphere - Fire"}, [][2]int{{21556, 21563}, {21576, 21576}}, ecoAlias},
	{Text{"pt": "Ecosfera de Varmunt - Geleira", "es": "Ecosfera de Varmunt: Glaciar", "en": "Varmunt's Biosphere - Ice"}, [][2]int{{21564, 21569}, {21571, 21571}}, ecoAlias},
	{Text{"pt": "Ecosfera de Varmunt - Cemitério", "es": "Ecosfera de Varmunt: Cementerio", "en": "Varmunt's Biosphere - Death"}, [][2]int{{21572, 21575}, {21577, 21579}}, ecoAlias},
	// Not on LATAM yet (ROADMAP 2027): the renewal's three maps (one MVP
	// each: Randgris, the Venomous Chimera, Gloom Under Night; damage taken
	// as the live block), Deep Level 1 (16 boss-protocol monsters, 10%) and
	// Deep Level Abyss (ten monsters rAthena knows only by ID).
	{Text{"pt": "Renovação das Ecosferas - bl_temple (em breve)", "es": "Renovación de las Ecosferas - bl_temple (próximamente)", "en": "Biosphere Renewal - bl_temple (coming soon)"}, [][2]int{{21920, 21927}}, ecoAlias + " renovacao templo temple"},
	{Text{"pt": "Renovação das Ecosferas - bl_venom (em breve)", "es": "Renovación de las Ecosferas - bl_venom (próximamente)", "en": "Biosphere Renewal - bl_venom (coming soon)"}, [][2]int{{21928, 21935}}, ecoAlias + " renovacao veneno venom"},
	{Text{"pt": "Renovação das Ecosferas - bl_soul (em breve)", "es": "Renovación de las Ecosferas - bl_soul (próximamente)", "en": "Biosphere Renewal - bl_soul (coming soon)"}, [][2]int{{21936, 21943}}, ecoAlias + " renovacao alma soul"},
	{Text{"pt": "Profundezas da Ecosfera - bl_depth1 (em breve)", "es": "Profundidades de la Ecosfera - bl_depth1 (próximamente)", "en": "Biosphere Deep Level 1 - bl_depth1 (coming soon)"}, [][2]int{{22140, 22155}}, ecoAlias + " profunda deep"},
	{Text{"pt": "Abismo da Ecosfera - bl_depth2 (em breve)", "es": "Abismo de la Ecosfera - bl_depth2 (próximamente)", "en": "Biosphere Deep Level Abyss - bl_depth2 (coming soon)"}, [][2]int{{22252, 22261}}, ecoAlias + " profunda deep abyss"},
}

// MonsterPlace is the place a monster is listed under; nil when unknown.
func MonsterPlace(id int) Text {
	if p := placeOf(id); p != nil {
		return p.name
	}
	return nil
}

func placeOf(id int) *monsterPlace {
	for i, p := range monsterPlaces {
		for _, r := range p.ranges {
			if id >= r[0] && id <= r[1] {
				return &monsterPlaces[i]
			}
		}
	}
	return nil
}

// placeMatches reports a search that asks for the monster's place.
func placeMatches(id int, words []string) bool {
	p := placeOf(id)
	if p == nil {
		return false
	}
	for _, n := range p.name {
		if containsAll(Normalize(n+" "+p.alias), words) {
			return true
		}
	}
	return false
}
