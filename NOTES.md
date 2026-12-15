# FitGirl repacks on Linux: notes

How the extractor works, why it is built this way, and what is still open.

## Approach

The installer's failures under Wine/Proton (hangs, `unarc.dll` error -11)
happen with or without Lutris, on any filesystem, with any CPU count and with
any game, so they aren't caused by the environment.

The InnoSetup wizard doesn't decompress anything itself. It calls
`unarc.dll`'s `FreeArcExtract` with the right paths. `fitgirl-extract` does
the same from a small host program (`unarc.exe`) under plain Wine, which skips
the wizard, `ISDone.dll` and their bugs.

`CLS-srep.dll` is replaced by its own bridge (`src/cls-srep.c`). FitGirl's copy
crashes (c0000005) under this loader, and named shared memory under Wine needs
the `Global\` prefix to be visible across processes.

## How an install runs

1. `innoextract --dump setup.exe`. `{tmp}` files are the installer's tools.
   `{app}` files (`_Redist/`, `fitgirl.md5`) are copied into the game dir.
2. Prepare the tools: replace `fgrplc` in `arc.ini` with the CPU count minus 1
   (what `fnr.exe` does), and point `CLS.ini`'s `TempPath` at `.\temp`, which
   must exist.
3. `setup-recipe -0 setup.exe` dumps the installer's steps from its compiled
   PascalScript. They are replayed in order:
   - **extract**: each archive goes to its recorded destination, with
     `{app}`/`{tmp}`/`{src}` mapped to the game dir, the tools dir and the
     repack dir. `filter=<dir>` installs only that folder, without the folder
     itself.
   - Consecutive extracts run as one parallel batch. Each worker gets its own
     copy of `tools/`, because helpers use fixed temp file names relative to
     their working directory. An extract into `{tmp}` gets its own batch,
     since later archives need the codecs it unpacks. If two archives in a
     batch wrote the same file, the later ones are re-extracted alone and in
     order, so the later copy wins as it does in the real installer.
   - **command**: run under Wine in a scratch prefix (no display,
     `WINEDEBUG=-all`). Exit codes are ignored, like the real installer does.
   - **remove**: deferred to the end of the batch.
   - After a skipped optional archive, the steps up to the next archive are
     skipped when they name a file that doesn't exist.
4. Verify every file in `fitgirl.md5` (case-insensitive paths). `.addon`
   manifests from optional archives are checked as warnings only.

`--no-recipe` (or a missing `setup-recipe`) falls back to extracting every
archive in parallel into the game dir, then `fgpack-finish` and the repack's
`mover/*.bat`.

`fitgirl-install` builds one template prefix (VC++ runtimes) and copies it for
each game.

## Extraction watchdog

Some external compressors (xtool) hang on exit under Wine after writing all
their output. Each worker runs in its own process group. After
`FITGIRL_EXTRACT_STALL_TIMEOUT` (60 s) without log growth, the group is
killed. The archive only counts as done if the worker's last `write` counter
equals the archive's `origsize` from `unarc.dll l`. Helpers can outlive their
process group, so every process with a path under the worker's directory is
killed as well.

All workers inherit `oom_score_adj` 1000, so under memory pressure the OOM
killer takes them before the desktop. `cls-magic2_x64.exe` alone can use about
12 GB.

## FitGirl helper tools

| Tool | What it does |
|---|---|
| `fnr.exe <file> <string> <n>` | Replaces `<string>` with the logical CPU count + `<n>` (n ≤ 0). |
| `x6.exe <f1> <f2> <offset>` | Writes `f2` into `f1` at `offset`, growing `f1`; `len` appends. |
| `x2.exe` | Sparse byte patch. |
| `x5.exe` | `hpatchz` (HDiffPatch); seen patches are uncompressed `HDIFF13`. |
| `x5n.exe -f . <patch> .` | HDiffPatch folder patch, checksummed with `fadler64`. |
| `x2n.exe` | Rebuilds PAK files; writes the output name in lowercase. |
| `fsb.exe` | Remuxes chained Ogg Vorbis into an FSB5 sound bank. |
| `fart.exe -w <glob> <from> <to>` | Placeholder replace: `fitgirl-path` → `{app}`, `fitgirl2-path` → `{tmp}`, `fitgirl3-path` → `{src}`. |
| `run.exe "<title>" <url> "<list>" 0` | Runs each line of `<list>` behind a progress window; does nothing without a display. |
| `xtool.exe`, `rtool.exe` | xtool precompressor; `rtool` is a build with Oodle embedded. |
| `oo2rec*.exe` | Oodle recompressors for the `doodle*` methods. |

## unarc.dll details

- In the progress callback, `read` is bytes read from the compressed `.bin`
  and `write` is decompressed output. Both are 32-bit and wrap; a drop of
  more than 1 GiB between polls is counted as a wrap. The log's `total` line
  is the compressed size.
- `unarc.dll l` prints `origsize <MiB> <low 32 bits>`; the MiB figure is only
  good for counting wraps.
- Some repacks ship placeholder volumes that aren't archives, and `unarc.dll`
  crashes on them. Real archives start with `ArC\x01`.
- Once an external compressor runs on `<stdin>`/`<stdout>`, the process's
  original stdout handle can end up in that compressor's output, so
  `unarc.exe` logs through a private, non-inheritable copy.
- `cls-srep_x64.exe` sometimes exits with code 4 without sending "finish".
  The bridge treats the exit as end of stream.
- srep spills to a temp file in `TempPath` on big archives and crashes if the
  folder is missing. That shows up as "archive data corrupted" and depends on
  free memory, so it looks random.

## Wine, Proton and Lutris quirks

- Lutris sets `PROTON_USE_WINED3D=1` unless the runner config has `dxvk: true`,
  so games are registered with `dxvk: true` and `vkd3d: true`.
- `lutris -i` always opens the install GUI; there is no headless install.
- `umu-run createprefix` exits non-zero even when the prefix is fine.
- winetricks' `vcrun2022` is an old build and leaves the x64 install
  incomplete. Newer Unreal Engine games check the runtime version (UE 5.6+
  wants ≥ 14.50.35719).
- umu's container can't see `/tmp` paths; keep installers under `$HOME`.
- `PROTON_LOG` may write nothing; capture `WINEDEBUG` output from stderr.
- `icotool -x --index=N` ignores the index, and icon entries can be truncated
  or bogus, so only icons that fully decode are used. Unreal Engine games keep
  their real icon in `*/Binaries/Win64/*-Shipping.exe`.
- `wineserver -k` doesn't wait, and a dying server rewrites the prefix's
  `.reg` files. String-matched `pkill -f` misses orphaned helpers.
- Run Wine helpers without `DISPLAY`/`WAYLAND_DISPLAY`, so crash dialogs
  can't pop up on the desktop.
- MangoHud scaling reads the primary display when the game starts.

## Known limitations and open work

- **lolz (`lolzi`) archives don't extract.** The 32-bit `unarc.exe` runs out of
  address space; with large-address-aware it spins on 0-byte allocations.
  There is no native lolz decoder.
- **Manifests that assume an optional archive.** Some `fitgirl.md5` files list
  the variant of a file that an optional archive patches in. With that
  optional skipped, verification fails. Files named by a skipped optional's
  follow-up steps should only warn, and `--check-only` needs those names too.
- **Intermediate archives are left behind.** Inner archives that recipe steps
  extract (e.g. `*.fga_`) aren't deleted afterwards.
- **Recipe quirks not automated:** `x2n.exe`'s lowercase output name is not
  normalised before the next step, and a recipe `rd` runs even when the build
  before it failed.
- **Uninstall.** Lutris 0.5.22's "Delete Files" trashes through the
  `org.freedesktop.portal.Trash` portal, which can return "not trashed" and
  leave the folder in place. There is no `fitgirl-uninstall` yet (Lutris
  config and `pga.db` row, game dir, icons, cover art, shortcut).
- **Untested:** `run_movers`, optional archives whose follow-up steps patch
  base files (e.g. voice-over packs), and the failure path that keeps logs and
  prints a retry command.
