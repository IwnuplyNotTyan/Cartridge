{
  description = "🕹️ Cartridge ~ All emulators just here";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
    nixpkgs-darwinx86.url = "github:NixOS/nixpkgs/nixpkgs-26.05-darwin";
  };

  outputs = { self, nixpkgs, nixpkgs-darwinx86, ... }:
    let
      systems = [
        "x86_64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      pkgsFor = system:
        if system == "x86_64-darwin"
        then nixpkgs-darwinx86.legacyPackages.${system}
        else nixpkgs.legacyPackages.${system};
      # nixpkgs-darwinx86 tracks Go 1.27.5 on every platform, while the
      # unstable input can lag behind on security fixes. Use it for the
      # toolchain so release builds get the fixed standard library.
      goPkgsFor = system: nixpkgs-darwinx86.legacyPackages.${system};
      version = "0.1.0";
      hmModule = import ./nix/home-manager.nix { inherit self; };
      mkCartridge = pkgs: goPkgs: (pkgs.buildGo127Module.override {
        go = goPkgs.go_1_27;
      }) {
        pname = "cartridge";
        inherit version;
        src = self;

        # Updated automatically by nix/update-vendor-hash.sh.
        # Run it locally after changing go.mod/go.sum:
        #   ./nix/update-vendor-hash.sh
        vendorHash = "sha256-VJM4sktXfxchgFGnIAK5Pp9eIsFDn0kZIMHBkHyY0Dc=";

        ldflags = [
          "-s"
          "-w"
        ];

        meta = {
          description = "Retro games manager ✨";
          mainProgram = "cartridge";
        };
      };
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = pkgsFor system;
          goPkgs = goPkgsFor system;
        in
        {
          default = mkCartridge pkgs goPkgs;
        });
      homeModules.default = hmModule;
      devShells = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              (goPkgsFor system).go_1_27
              gotools
              golangci-lint
              govulncheck
              gosec
              actionlint
              shellcheck
            ];
          };
        });
    };
}
