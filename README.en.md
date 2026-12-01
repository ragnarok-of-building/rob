<div align="center">

[Português](README.md) · **English**

<img src="docs/img/icon.png" width="96" alt="">

# Ragnarok of Building

**Put together your Ragnarok Online LATAM build, see the damage and find out what to improve.**

[![Tests](https://img.shields.io/github/actions/workflow/status/ragnarok-of-building/rob/ci.yml?branch=main&label=tests)](../../actions)
[![MIT License](https://img.shields.io/badge/license-MIT-lightgrey)](LICENSE)

## [▶️ Open the simulator](https://ragnarok-of-building.github.io/rob/)

Runs in the browser, nothing to install · in Portuguese, English and Spanish

</div>

![Equipment window](docs/img/equipamento.png)

## What it does

- **The whole build:** stats, traits, skill tree, equipment, cards, enchants, random options, refine, grade, shadow gear, costumes (with costume stones, Dual ones in the garment too), ammo and pet. Hover a worn item to see its cards, enchants and random options.
- **Damage against any monster in the catalog:** normal, critical, hit chance, hits to kill and DPS, with a table of your skills. The Summary shows the target's race, element and size, the skill's fixed cast and how much is left to remove, and a grid with the damage of each attack element (a click switches the element, like a converter).
- **Autocasts:** skills your gear casts when you use another one count in the damage per use, in a bar of their own.
- **Replay import (`.rrf`):** reads the recorded character and sums up the recording's damage, with the average, minimum, maximum and biggest critical of each skill.
- **Optimizer:** tries items, cards and enchants and shows what each swap gains.
- **Optimize stats:** spends the status points (only those left, or all of them again), with locks and minimums per stat, and can keep the variable cast, the ASPD and the status immunities.
- **Best item, Best card and Best random options:** rank the options for a slot, counting sets; Best random options tries a worn item's random options, alone and in pairs, with LATAM's lists.
- **Pick the goal:** all of these searches rank by damage, defense, Max HP, crit, crit damage, ASPD or cast time (variable, fixed and after-cast delay).
- **Comparisons:** the ↔ button of every equipment slot compares another piece right there, several at once, with the damage now → new in the Summary and what each piece gains; also items side by side, sets (cards included) and trait distributions.
- **Where each reduction comes from:** the variable cast tip in the Stats window (Alt+A) lists every source of the cast and after-cast delay reductions.
- **Share:** a link or a code to send to a friend.
- **LATAM data:** items, texts, skills and icons (items, skills and classes) come from the LATAM client, up to the 2026-11-24 patch.

| Damage | Comparing a piece (damage now → new) |
|---|---|
| ![Damage](docs/img/calculos.png) | ![Equipment comparison](docs/img/comparar-equipamento.png) |
| **Optimize stats** | **Best random options** |
| ![Optimize stats](docs/img/otimizar-atributos.png) | ![Best random options](docs/img/melhores-bas.png) |

<details>
<summary>More screens: a worn item's tip, compare traits, skill tree</summary>

![Worn item tip](docs/img/dica-item.png)
![Compare traits](docs/img/comparar-talentos.png)
![Skill tree](docs/img/habilidades.png)

</details>

The screens use the dark theme, the default; the light theme is in the Settings.

## How to use it

1. Open **[ragnarok-of-building.github.io/rob/](https://ragnarok-of-building.github.io/rob/)** in Chrome, Edge or Firefox, preferably on a computer.
2. Pick your class or click **Import replay**.

You don't need to install anything or have the game. Builds are kept in this browser; to take them to another one, use **Saved builds (Alt+C) → Export**, then **Import** in the other browser. To send a build to someone, use **Share → Link**. Press **Alt+H** to see the shortcuts.

The language is chosen in the settings; the screenshots here are in Portuguese.

> **Used the Windows program?** It has been discontinued, and new features now ship only on the site. To bring your builds over, open **Saved builds (Alt+C) → Import** on the site and pick the `builds.json` in the program's folder.

## Does the damage match the game?

The formulas come from latam-ro-calc, bROWiki and rAthena, and are checked against replays from the LATAM server. These already match the recording, for example:

- **Meister:** Triple Laser and Spark Blaster within 0.5%, with Rush Quake.
- **Night Watch:** damage (The Vigilante at Night with a Gatling, Intensive Aim) and Max HP/SP across 21 replays at levels 201 to 227.
- **Inquisitor:** its four skills inside the calculated min~max.

Other skills still need more data. This is a **beta**.

Found a wrong number? [Open an issue](../../issues) with the **replay (`.rrf`)** and a screenshot of the **Stats window (Alt+A)** with your traits.

## What's new

**2026-11-27 to 2026-12-01**

- Optimize stats, Best random options and new goals in every "best" list.
- The calculation is about 4× faster, with the same results.
- DPS and the attack's times in the Summary; the fixed cast and what is left to remove.
- Attack element grid; the target's race, element and size in the Summary.
- Gear autocasts in the damage per use; item texts that name several skills now count for each of them.
- Catalog from the 2026-11-24 patch (Christmas costumes, Good and Evil crowns and boots) and formulas from latam-ro-calc 0.1.235.
- Smith line: Triple Laser and Rage Thorns crit at the full chance with half the crit damage; Power Thrust, Maximum Power Thrust, Weapon Perfection and Power Maximize; Adrenaline Rush with attack speed; Rush by level and Quake on the target.
- Night Watch: The Vigilante at Night ignores DEF with a Gatling; Intensive Aim and focus points read from replays; the [Costume] Snowman bonus; base HP/SP measured in game.
- Spirit spheres as mastery ATK (Inquisitors start with 15); Automatron Shield without the skill modules.
- Class icons; a question before saving over a build with the same name.
- An **About** tab with the project, the credits and Ko-fi support.

## For developers

Written in Go with [Gio](https://gioui.org), compiled to WebAssembly and published on GitHub Pages. How to build, import the data, regenerate the formulas and publish: [docs/DESENVOLVIMENTO.md](docs/DESENVOLVIMENTO.md).

## Contributors

- **[edudebortoli](https://github.com/edudebortoli)**: the Linux version and the AppImage package ([PR #2](../../pull/2)).

Want to help? Issues and pull requests are welcome.

## Support

The simulator is free and nothing is locked. If it helped you, you can support it on **[Ko-fi](https://ko-fi.com/loonguinho)** (card or PayPal, from any country).

## Credits

- **[latam-ro-calc](https://github.com/adsonpleal/latam-ro-calc)** and **[rrfparser](https://github.com/adsonpleal/rrfparser)**, by Adson Leal (MIT): LATAM formulas and monsters, and the reference for the replay format.
- **[bROWiki](https://browiki.org)**: skill tables, used to check the formulas.
- **[rAthena](https://github.com/rathena/rathena)** (GPL-3.0): class, item and monster tables.
- **[Divine Pride](https://www.divine-pride.net)**: the stats of some monsters.

What comes from each source is detailed in [docs/DESENVOLVIMENTO.md](docs/DESENVOLVIMENTO.md#credits).

## License

The code is under the [MIT license](LICENSE). The game's data and images are not covered by it: Ragnarok Online is © Gravity Co., Ltd. This is a fan project, not affiliated with Gravity.
