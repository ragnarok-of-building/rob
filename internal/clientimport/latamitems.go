package clientimport

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"

	"ragnarok-of-building/internal/gamedata"
)

var reLatamSlots = regexp.MustCompile(`\s*\[\d+\]$`)

// latamConsumable is latam-ro-calc's ItemTypeId.CONSUMABLE.
const latamConsumable = 3

// LatamItemScripts copies latam-ro-calc's item scripts (item.json, MIT) to
// the catalog's items (Item.Latam), with the English name its EQUIP[...]
// conditions match on: the bonus lines (lists of strings) and the autocasts
// on an attack (Item.LatamAuto). Left out: autocasts that need a
// transformation on (requiredEffect) and those on using a skill, which the
// descriptions give (autoOnSkill). Returns how many items got a script.
func LatamItemScripts(path string, c *gamedata.Catalog) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var items map[string]struct {
		ID     int                        `json:"id"`
		Type   int                        `json:"itemTypeId"`
		Name   string                     `json:"name"`
		Script map[string]json.RawMessage `json:"script"`
	}
	if err := json.Unmarshal(b, &items); err != nil {
		return 0, err
	}
	n := 0
	for _, li := range items {
		it := c.Items[li.ID]
		if it == nil {
			continue
		}
		it.LatamName = strings.TrimSpace(reLatamSlots.ReplaceAllString(li.Name, ""))
		script := map[string][]string{}
		for k, raw := range li.Script {
			if k == "autoCast" {
				var rules []struct {
					gamedata.LatamAuto
					Effect string `json:"requiredEffect"`
				}
				if err := json.Unmarshal(raw, &rules); err != nil {
					return n, err
				}
				it.LatamAuto = nil
				for _, r := range rules {
					if r.Effect == "" && r.Trigger != "skill-use" {
						it.LatamAuto = append(it.LatamAuto, r.LatamAuto)
					}
				}
				continue
			}
			var lines []string
			if json.Unmarshal(raw, &lines) != nil || len(lines) == 0 {
				continue
			}
			if p, ok := strings.CutPrefix(k, "chance__"); ok {
				if it.LatamProcs == nil {
					it.LatamProcs = map[string][]string{}
				}
				it.LatamProcs[p] = lines
				continue
			}
			script[k] = lines
		}
		if len(script) > 0 && li.Type == latamConsumable {
			it.LatamUse = script
			continue
		}
		if len(script) > 0 {
			it.Latam = script
			n++
		}
	}
	return n, nil
}
