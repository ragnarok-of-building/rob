package view

import "fmt"

// Icon paths (items, skills, monsters, classes), as Divine Pride's static
// site has them; internal/icons.Served answers them from the client's icons.
func ItemIcon(id int) string { return fmt.Sprintf("images/items/item/%d.png", id) }

// ItemArt is the item window's picture (75x100, on white).
func ItemArt(id int) string { return fmt.Sprintf("images/items/collection/%d.png", id) }

func SkillIcon(id int) string   { return fmt.Sprintf("images/skill/%d.png", id) }
func MonsterIcon(id int) string { return fmt.Sprintf("images/mobs/png/%d.png", id) }
func JobIcon(id int) string     { return fmt.Sprintf("images/jobs/icon_jobs_%d.png", id) }
