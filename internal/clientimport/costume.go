package clientimport

import (
	"regexp"
	"strings"

	"ragnarok-of-building/internal/gamedata"
)

// Costume enchant stones (Mestre II (Meio), ATQ +1% (Topo)...) have no
// location in rAthena: the client names their position. They get it here so
// each one fits only its costume slot.
//
// Some name none (Fixa 1, Troca de FOR, Ganância...): the stone item taken
// to the Loja Fashion does ("Pedra de Fixa -0,5 (Capa)"), and shares the
// enchant's LATAM name, so the enchant takes its position from it.
// "(Dual)" stones are the garment's second stone (rAthena *_Robe_D).
var reCostumeStone = regexp.MustCompile(`\((Topo|Meio|Baixo|Capa|Dual)\)\s*$`)

var costumeStoneLoc = map[string]string{
	"Topo": "Costume_Head_Top", "Meio": "Costume_Head_Mid", "Baixo": "Costume_Head_Low",
	"Capa": "Costume_Garment", "Dual": "Costume_Garment",
}

// CostumeStones sets the costume slot of every stone; it returns how many.
func CostumeStones(c *gamedata.Catalog) int {
	// Positions the Loja Fashion's stone items name, by LATAM name.
	byLatam := map[string]string{}
	for _, it := range c.Items {
		if it.Type == "Card" || it.LatamName == "" {
			continue
		}
		name := strings.TrimSpace(it.Name.Get("pt"))
		if !strings.HasPrefix(name, "Pedra de ") {
			continue
		}
		if m := reCostumeStone.FindStringSubmatch(name); m != nil {
			byLatam[it.LatamName] = m[1]
		}
	}
	n := 0
	for _, it := range c.Items {
		if it.Type != "Card" {
			continue
		}
		pos := ""
		if m := reCostumeStone.FindStringSubmatch(strings.TrimSpace(it.Name.Get("pt"))); m != nil {
			pos = m[1]
		} else if it.SubType == "Enchant" && len(it.Locations) == 0 && it.LatamName != "" {
			pos = byLatam[it.LatamName]
		}
		if pos == "" {
			continue
		}
		it.Locations = []string{costumeStoneLoc[pos]}
		if it.SubType == "" {
			it.SubType = "Enchant"
		}
		n++
	}
	return n
}
