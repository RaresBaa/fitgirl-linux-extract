# fitgirl-linux-extract

Install FitGirl repacks on Linux without running their installer and without
a Windows VM.

A repack's `setup.exe` tends to hang or fail with "archive data corrupted"
under Wine. This project skips the installer: it calls the repack's own
`unarc.dll` from a small host program under plain Wine, replays the steps
`setup.exe` would run, and checks the result against the repack's own
checksums. `fitgirl-install` then sets up a Proton prefix and adds the game to
Lutris.

## What's included

- **`fitgirl-extract`** extracts a repack into a folder and verifies it
  against `_Redist/fitgirl.md5`.
- **`fitgirl-install`** picks a repack, extracts it, creates a Proton prefix
  with the VC++ runtimes, installs the bundled redists, registers the game in
  Lutris (with a MangoHud overlay) and adds a desktop shortcut.

## Requirements

- x86_64 Linux with [Nix](https://nixos.org) and flakes enabled. The flake
  provides Wine, innoextract, winetricks and the other tools.
- For `fitgirl-install`:
  - Lutris with a Proton build, by default `proton-cachyos` in Lutris's wine
    runners;
  - umu-run, which Lutris downloads into its runtime;
  - MangoHud, since the overlay is turned on for every game.

Without Nix, the scripts run straight from a checkout if Wine, innoextract,
a mingw-w64 i686 cross compiler and Go are on `PATH`.

## Usage

### Install a game

```sh
nix run github:RaresBaa/fitgirl-linux-extract
```

The first run writes `~/.config/fitgirl-install/config`. Set the two paths in
it:

```sh
SOURCE_DIR=/mnt/games/repacks   # one subfolder per repack (setup.exe + fg-*.bin)
INSTALL_DIR=~/Games
```

Run it again and pick a repack (with `fzf` when available), or pass part of
its name:

```sh
nix run github:RaresBaa/fitgirl-linux-extract -- "Elden Ring"
```

Optional archives (`fg-optional-*.bin`: language packs, videos) are offered
in a list. If the game folder already exists, you can overwrite it, or keep
it, verify it and only redo the prefix and Lutris steps.

### Extract only

```sh
nix run github:RaresBaa/fitgirl-linux-extract#fitgirl-extract -- \
  "/mnt/games/repacks/Some Game [FitGirl Repack]" -o ~/Games/some-game
```

| Option | Effect |
|---|---|
| `--only fg-02.bin,fg-03` | Extract only these archives, e.g. to retry one that failed. |
| `--check-only` | Extract nothing; verify an existing output folder. |
| `--no-recipe` | Extract every archive in parallel instead of replaying `setup.exe`'s steps. |
| `--no-verify` | Skip the checksum check. |

Run `fitgirl-extract --help` for the full list.

### Environment variables

| Variable | Default | Effect |
|---|---|---|
| `FITGIRL_EXTRACT_OPTIONAL` | (none) | Optional archives to include, space-separated, without the `fg-optional-` prefix, e.g. `"german-vo"`. |
| `FITGIRL_EXTRACT_JOBS` | CPU count | Parallel jobs for command lists and checksums. |
| `FITGIRL_EXTRACT_STALL_TIMEOUT` | `60` | Seconds without progress before a worker is treated as hung. |
| `FITGIRL_INSTALL_PROTON_DIR` | Lutris's `proton-cachyos-x86_64` | Proton build to use. |
| `FITGIRL_INSTALL_UMU_RUN` | Lutris's `umu-run` | umu-run to use. |
| `FITGIRL_INSTALL_MANGOHUD_CONFIG` | compact top-left line | MangoHud config; empty disables the overlay. |

## NixOS and home-manager

Add the flake as an input, then use one of its modules to install both
commands and write the config file:

```nix
# flake.nix
inputs.fitgirl.url = "github:RaresBaa/fitgirl-linux-extract";

# home-manager
imports = [ inputs.fitgirl.homeManagerModules.default ];
programs.fitgirlInstall = {
  enable = true;
  sourceDir = "/mnt/games/repacks";
  installDir = "/home/me/Games";
};

# or NixOS, without home-manager
imports = [ inputs.fitgirl.nixosModules.default ];
services.fitgirlInstall = {
  enable = true;
  user = "me";
  sourceDir = "/mnt/games/repacks";
  installDir = "/home/me/Games";
};
```

## Limitations

- Repacks whose archives use lolz compression don't extract.
- Extraction can use more than 10 GB of RAM on large repacks. Installed games
  can be several times larger than the repack.
- Some checksum manifests assume an optional archive is installed. Without
  it, those files fail verification.
- Removing a game from Lutris can leave its folder behind.

[NOTES.md](NOTES.md) covers how it works in more detail, and the open issues.

## Credits

- `src/unarc.cpp`, `src/cls-srep.c` and the original extraction script are
  based on [hakan-demirli's work in Bioruebe/UniExtract2#82](https://github.com/Bioruebe/UniExtract2/issues/82#issuecomment-4232872212).
- [lucasew/garotafitness](https://github.com/lucasew/garotafitness) (MIT)
  reads `setup.exe`'s install steps. Its x2, fsb and x5 code is vendored in
  `tools/fgpack-finish`; see [NOTICE.md](tools/fgpack-finish/NOTICE.md).
- [Razor12911/xtool](https://github.com/Razor12911/xtool) (MIT), the source
  of the `xtool.exe` that repacks bundle, explained its container format.
- [pisek/fitgirl-extractor](https://github.com/pisek/fitgirl-extractor) takes
  the same `FreeArcExtract` approach in Zig.
- `x5.exe` is `hpatchz` from [sisong/HDiffPatch](https://github.com/sisong/HDiffPatch).

## License

GPL-3.0-or-later; see [LICENSE](LICENSE). Vendored third-party code keeps its
own license, as noted in the files concerned.
