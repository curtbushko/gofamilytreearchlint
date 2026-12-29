{
  description = "gofamilytreearchlint development tools";

  # 26.05 retains Intel Mac support; newer unstable revisions have dropped it.
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-26.05-darwin";

  inputs.golang-shared-configs.url = "github:curtbushko/golang-shared-configs";

  outputs = { self, nixpkgs, golang-shared-configs }:
    let
      goVersion = "27"; # Select the Go minor series; nixpkgs pins the patch release.

      supportedSystems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forEachSupportedSystem = f: nixpkgs.lib.genAttrs supportedSystems (system: f {
        inherit system;
        pkgs = import nixpkgs {
          inherit system;
          config.allowUnfree = true;
          overlays = [ self.overlays.default ];
        };
      });

    in
    {
      overlays.default = final: prev: {
        go = final."go_1_${toString goVersion}";
      };

      devShells = forEachSupportedSystem ({ pkgs, system }:
        let
          sharedConfigs = golang-shared-configs.packages.${system}.all-configs;
          make-wrapper = pkgs.writeShellScriptBin "make" ''
            exec ${pkgs.go-task}/bin/task "$@"
          '';
        in {
        default = pkgs.mkShell {
          packages = with pkgs; [
            docker
            xz
            coreutils
            # go (version is specified by overlay)
            go
            go-task
            gotools
            golangci-lint
            sharedConfigs
            make-wrapper
          ];

          shellHook = ''
            # Auto-pull if on main branch
            if [ "$(git rev-parse --abbrev-ref HEAD 2>/dev/null)" = "main" ]; then
              echo "On main branch, pulling latest changes..."
              git pull --quiet || true
            fi
            
            cp -f ${sharedConfigs}/.golangci.yml .golangci.yml
          '';
        };
      });
    };
}
