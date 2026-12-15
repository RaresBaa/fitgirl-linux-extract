{
  description = "Extract FitGirl repacks on Linux and install them into Lutris via Proton, without a Windows VM";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      system = "x86_64-linux";
      # steam-run pulls in the unfree steam-unwrapped, for its runtime libraries.
      pkgs = import nixpkgs { inherit system; config.allowUnfree = true; };
      lib = pkgs.lib;

      meta = {
        homepage = "https://github.com/RaresBaa/fitgirl-linux-extract";
        license = lib.licenses.gpl3Plus;
        platforms = [ "x86_64-linux" ];
      };

      mingw = pkgs.pkgsCross.mingw-msvcrt-i686;
      mcfgthread = mingw.windows.mcfgthreads;

      # Cross-compiles the helpers (unarc.exe, CLS-srep.dll) used to call
      # unarc.dll's FreeArcExtract.
      fitgirl-extract-tools = pkgs.stdenv.mkDerivation {
        pname = "fitgirl-extract-tools";
        version = "1.0.0";
        src = ./src;
        dontUnpack = true;
        nativeBuildInputs = [ mingw.buildPackages.gcc ];

        buildPhase = ''
          runHook preBuild
          export CPATH="${mcfgthread.dev}/include"
          i686-w64-mingw32-g++ -o unarc.exe "$src/unarc.cpp" -static -L${mcfgthread}/lib
          i686-w64-mingw32-gcc -shared -static -o CLS-srep.dll "$src/cls-srep.c" \
            -lkernel32 -luser32 -L${mcfgthread}/lib -lmcfgthread
          runHook postBuild
        '';

        installPhase = ''
          runHook preInstall
          mkdir -p "$out"
          cp unarc.exe CLS-srep.dll "$out/"
          runHook postInstall
        '';

        meta = meta // { description = "Windows helpers for calling unarc.dll under Wine"; };
      };

      # Prints setup.exe's install steps so fitgirl-extract can replay them.
      setup-recipe = pkgs.buildGo127Module {
        pname = "setup-recipe";
        version = "1.0.0";
        src = ./tools/setup-recipe;
        vendorHash = "sha256-kcDh3kWuyjtxJmpaRTZNFUKyDrAzGrgqHuNdmk0cnDk=";

        meta = meta // {
          description = "Print the install steps of a FitGirl setup.exe";
          mainProgram = "setup-recipe";
        };
      };

      # Finishes leftover .fgpack files on the --no-recipe path.
      fgpack-finish = pkgs.buildGoModule {
        pname = "fgpack-finish";
        version = "1.0.0";
        src = ./tools/fgpack-finish;
        vendorHash = null;

        meta = meta // {
          description = "Patch and remux leftover .fgpack files from FitGirl repacks";
          mainProgram = "fgpack-finish";
        };
      };

      # What the scripts call besides bash builtins.
      basePath = with pkgs; [ coreutils findutils gnugrep gnused gawk ];

      fitgirl-extract = pkgs.stdenv.mkDerivation {
        pname = "fitgirl-extract";
        version = "1.0.0";
        src = ./.;
        nativeBuildInputs = [ pkgs.makeWrapper ];
        dontBuild = true;

        installPhase = ''
          runHook preInstall
          mkdir -p "$out/bin"
          cp fitgirl-extract "$out/bin/fitgirl-extract"
          chmod +x "$out/bin/fitgirl-extract"
          cp -r tools "$out/bin/tools"
          wrapProgram "$out/bin/fitgirl-extract" \
            --prefix PATH : ${lib.makeBinPath (basePath ++ [ pkgs.wineWow64Packages.stable pkgs.innoextract setup-recipe fgpack-finish pkgs.util-linux ])} \
            --set FITGIRL_EXTRACT_CACHE_DIR ${fitgirl-extract-tools}
          runHook postInstall
        '';

        meta = meta // {
          description = "Extract a FitGirl repack with Wine and verify it";
          mainProgram = "fitgirl-extract";
        };
      };

      fitgirl-install = pkgs.stdenv.mkDerivation {
        pname = "fitgirl-install";
        version = "1.0.0";
        src = ./.;
        nativeBuildInputs = [ pkgs.makeWrapper ];
        dontBuild = true;

        installPhase = ''
          runHook preInstall
          mkdir -p "$out/bin"
          cp fitgirl-install "$out/bin/fitgirl-install"
          chmod +x "$out/bin/fitgirl-install"
          install -m755 fitgirl-mangohud-scale "$out/bin/fitgirl-mangohud-scale"
          wrapProgram "$out/bin/fitgirl-install" \
            --prefix PATH : ${lib.makeBinPath (basePath ++ [
              fitgirl-extract
              pkgs.sqlite
              pkgs.fzf
              pkgs.steam-run
              pkgs.lutris
              pkgs.innoextract
              pkgs.wineWow64Packages.stable
              pkgs.xdg-user-dirs
              pkgs.icoutils
              pkgs.imagemagick
              pkgs.curl
              pkgs.binutils
              pkgs.winetricks
            ])}
          runHook postInstall
        '';

        meta = meta // {
          description = "Install a FitGirl repack into Lutris with Proton";
          mainProgram = "fitgirl-install";
        };
      };

      # Proton and umu-run are not provided here: they're expected from the
      # system. Set FITGIRL_INSTALL_PROTON_DIR / FITGIRL_INSTALL_UMU_RUN if they
      # aren't found.

      mkConfigFile = sourceDir: installDir: ''
        SOURCE_DIR=${sourceDir}
        INSTALL_DIR=${installDir}
      '';
    in
    {
      packages.${system} = {
        inherit fitgirl-extract fitgirl-install fitgirl-extract-tools setup-recipe fgpack-finish;
        default = fitgirl-install;
      };

      apps.${system} = {
        fitgirl-extract = {
          type = "app";
          program = "${fitgirl-extract}/bin/fitgirl-extract";
        };
        fitgirl-install = {
          type = "app";
          program = "${fitgirl-install}/bin/fitgirl-install";
        };
        default = self.apps.${system}.fitgirl-install;
      };

      # For a home-manager setup: programs.fitgirlInstall.{enable,sourceDir,installDir}
      homeManagerModules.default = { config, lib, pkgs, ... }:
        let
          cfg = config.programs.fitgirlInstall;
        in
        {
          options.programs.fitgirlInstall = {
            enable = lib.mkEnableOption "fitgirl-install";
            sourceDir = lib.mkOption {
              type = lib.types.str;
              description = "Folder containing FitGirl repack subfolders (e.g. an SMB mount).";
            };
            installDir = lib.mkOption {
              type = lib.types.str;
              description = "Where extracted games get installed.";
            };
          };

          config = lib.mkIf cfg.enable {
            home.packages = [ self.packages.${system}.fitgirl-extract self.packages.${system}.fitgirl-install ];
            home.file.".config/fitgirl-install/config".text = mkConfigFile cfg.sourceDir cfg.installDir;
          };
        };

      # For a plain NixOS config without home-manager:
      # services.fitgirlInstall.{enable,user,sourceDir,installDir}
      nixosModules.default = { config, lib, pkgs, ... }:
        let
          cfg = config.services.fitgirlInstall;
          home = config.users.users.${cfg.user}.home;
          group = let g = config.users.users.${cfg.user}.group; in if g == "" then "users" else g;
          configDir = "${home}/.config/fitgirl-install";
        in
        {
          options.services.fitgirlInstall = {
            enable = lib.mkEnableOption "fitgirl-install";
            user = lib.mkOption {
              type = lib.types.str;
              description = "User whose ~/.config/fitgirl-install/config gets written.";
            };
            sourceDir = lib.mkOption {
              type = lib.types.str;
              description = "Folder containing FitGirl repack subfolders (e.g. an SMB mount).";
            };
            installDir = lib.mkOption {
              type = lib.types.str;
              description = "Where extracted games get installed.";
            };
          };

          config = lib.mkIf cfg.enable {
            environment.systemPackages = [ self.packages.${system}.fitgirl-extract self.packages.${system}.fitgirl-install ];
            system.activationScripts.fitgirlInstallConfig.deps = [ "users" ];
            system.activationScripts.fitgirlInstallConfig.text = ''
              install -d -m 0755 -o ${cfg.user} -g ${group} ${lib.escapeShellArg configDir}
              cat > ${lib.escapeShellArg "${configDir}/config"} <<'FITGIRL_INSTALL_CFG_EOF'
              ${mkConfigFile cfg.sourceDir cfg.installDir}
              FITGIRL_INSTALL_CFG_EOF
              chown ${cfg.user}:${group} ${lib.escapeShellArg "${configDir}/config"}
            '';
          };
        };
    };
}
