{
  description = "sshatlas — a TUI atlas for your SSH config";

  # Channel tarball avoids GitHub API rate limits while still tracking nixos-unstable.
  inputs.nixpkgs.url = "https://channels.nixos.org/nixos-unstable/nixexprs.tar.xz";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "aarch64-darwin"
        "x86_64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];

      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system} system);
    in
    {
      packages = forAllSystems (
        pkgs: _: {
          default = pkgs.buildGoModule {
            pname = "sshatlas";
            version = "0.1.0";
            src = ./.;
            vendorHash = "sha256-nr0nEhYxhV1EAiBS0Sg0aRT51dcWymkKCQcht1M5yhA=";
            ldflags = [
              "-s"
              "-w"
              "-X main.version=0.1.0"
            ];
            meta = {
              description = "A TUI atlas for your SSH config";
              homepage = "https://github.com/seagalputra/sshatlas";
              license = pkgs.lib.licenses.mit;
              mainProgram = "sshatlas";
              platforms = pkgs.lib.platforms.unix;
            };
          };
        }
      );

      devShells = forAllSystems (
        pkgs: _: {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go_1_27
              gopls
              gotools
              golangci-lint
              delve
              # nixpkgs builds OpenSSH without GSSAPI by default, which makes it
              # reject "GSSAPIAuthentication" in Lima/Colima's ssh_config.
              (openssh.override { withKerberos = true; })
              git
              nixfmt
            ];

            GOTOOLCHAIN = "local";
          };
        }
      );

      formatter = forAllSystems (pkgs: _: pkgs.nixfmt);

      apps = forAllSystems (
        _: system: {
          default = {
            type = "app";
            program = "${self.packages.${system}.default}/bin/sshatlas";
            meta.description = "A TUI atlas for your SSH config";
          };
        }
      );
    };
}
