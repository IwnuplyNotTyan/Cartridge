<div align="center">
  <h1>🕹️ ~ Cartridge</h1>
  <p>All emulators just here</p>
</div>

<p align="center">
  <a href="https://github.com/IwnuplyNotTyan/Cartridge/actions/workflows/ci.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/IwnuplyNotTyan/Cartridge/ci.yml" alt="Build Status"/>
  </a>
  <img src="https://img.shields.io/github/license/IwnuplyNotTyan/Cartridge" alt="License"/>
  <img src="https://img.shields.io/github/stars/IwnuplyNotTyan/Cartridge" alt="Stars"/>
  <img src="https://img.shields.io/github/last-commit/IwnuplyNotTyan/Cartridge" alt="Last Commit"/>
</p>

<p align="center">
  <img src="https://github.com/IwnuplyNotTyan/Cartridge/blob/main/.github/screenshot.webp?raw=true" alt="Screenshot" style="border-radius: 15px;" >
</p>

---

# 💖 Usage

Write `~/.config/cartridge/recipes.json` or a recipes directory (one recipe per JSON file - just drop a downloaded file in), examples can be find [here](https://github.com/iwnuplynottyan/cartridge/tree/master/_examples)

Add games, mods (aka hack's) and cheats, install emulators and then play!

For CLI usage, check `--help`

## RetroAchievements

Set your RetroAchievements username and Web API key in the **RetroAchievements** tab in settings, or provide `RA_USERNAME` and `RA_API_KEY` as environment variables. Cartridge has built-in system IDs (for example, GBA `5` and SNES `3`) and tries to match games by ROM hash and title.

To pin a game to a specific RetroAchievements GameID, add its local SHA256 and the numeric GameID to `~/.config/cartridge/config.json`:

```json
{
  "ra": {
    "games": {
      "LOCAL_ROM_SHA256": 12345
    }
  }
}
```

Find the RA GameID in the game's page URL (`retroachievements.org/game/12345`). The local SHA256 is shown by `cartridge info <game> --format json` as the game's `id`. An entry in `ra.games` overrides automatic matching. View or refresh achievements with `cartridge ra <game>` or `cartridge ra <game> --sync`.

---

# 📚 Emulator support

|Emulator|Play|Mods|Cheats|
|--------|----|----|------|
|MGBA|✅|✅|✅|
|RetroArch|✅|✅|✅|
| OpenEmu|✅|✅|❌|
|Mesen|✅|✅|❔|
|Azahar (Plus)| ✅ |❌ |❌|


> [!TIP]
> Want expand this table? Open issue/pull request

---

# 🪻 Install

> [!IMPORTANT]
> Select ANSI OSC52[^1] as clipboard in TMUX

[^1]: See [tmux clipboard](https://github.com/tmux/tmux/wiki/Clipboard)

## ❄️ Nix
``` bash
nix run github:iwnuplynottyan/cartridge
```

> [!IMPORTANT]
> Using legacy nixpkgs for Intel Macs, because 26.11 dropped this arch [^2], may be unstable

[^2]: Check nixpkgs [changelog](https://nixos.org/manual/nixpkgs/unstable/release-notes#x86_64-darwin-26.11) about intel macos support state

<details>
 <summary><b>Home Manager</b></summary>

Add the flake input:

``` nix
{
  inputs.cartridge.url = "github:iwnuplynottyan/cartridge";
}
```

Import the module and configure it:

``` nix
{ inputs, ... }:
{
  imports = [ inputs.cartridge.homeModules.default ];

  programs.cartridge = {
    enable = true;
    romDir = "~/Documents/Games";
    lang = "en";
    showArt = true;

    steam = {
      autoAdd = true;
      prefix = "Cartridge";
    };
  };
}
```

Only the options you set are written to `~/.config/cartridge/config.json`.
The file is managed as a read-only store symlink, so changes made from the
TUI settings are not persisted while the module is enabled.

#### Isolated wrapped can be made like it:
``` nix
let
  emus = pkgs.buildEnv {
    name = "emus";
    paths = [ pkgs.retroarch ];
  };
  cartridge-wrapped = pkgs.symlinkJoin {
    name = "cartridge";
    paths = [ cartridgePkg ];
    nativeBuildInputs = [ pkgs.makeWrapper ];
    postBuild = ''
      wrapProgram $out/bin/cartridge --prefix PATH : ${emus}/bin
    '';
  };
in {
  home.packages = [ cartridge-wrapped ];
}
```

#### Download recipes:

``` nix
{
  home.file.".config/cartridge/recipes/retroarch.json".source = pkgs.fetchurl {
    url = "https://raw.githubusercontent.com/IwnuplyNotTyan/Cartridge/refs/heads/main/_examples/retroarch.json";
    sha256 = "sha256-470b+yHn2xTkEgbvxoLYTfTlKRKesphMK2KFcBtPvQ8=";
  };
}
```

</details>

## ⛏️ Build from source
```sh
git clone https://github.com/IwnuplyNotTyan/Cartridge && cd Cartridge
go mod download
go build -o ./bin/cartridge main.go
```

---

## 👩‍💻 Author
- [iwnuplynottyan](https://github.com/iwnuplynottyan)

---

## 🛠️ Libraries Used
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework, core architecture
    - [Bubbles](https://github.com/charmbracelet/bubbles) — Modular widgets/components
    - [Bloom](bloomfx.dev) — Visual effects
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
  - [Charmtone](github.com/charmbracelet/x/exp/charmtone) — Color Pallet
- [Log](https://github.com/charmbracelet/log) — Pretty logs
- [Go Osc52](https://github.com/aymanbagabas/go-osc52/v2) — Copy text to clipboard
- [Cobra](https://github.com/spf13/cobra) — CLI commands and flags
- [Fang](https://github.com/charmbracelet/fang) — Pretty help, errors and version
- [RomPatcher](https://github.com/olsonb97/RomPatcher.go) — Mods support
- [Go Runewidth](https://github.com/mattn/go-runewidth) — Wcwidth for go

---

## 📄 License
[MIT](https://github.com/IwnuplyNotTyan/Cartridge/blob/main/LICENSE).

<div align="center">
  <h1>Made with ❤️ </h1>
</div>
