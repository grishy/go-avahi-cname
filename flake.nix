{
  description = "Publish mDNS CNAME records for this host through Avahi";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        # The git tag is the release version. A flake build knows only the commit.
        version = self.shortRev or self.dirtyShortRev or "unknown";
      in
      {
        packages.default = pkgs.buildGo127Module {
          pname = "go-avahi-cname";
          inherit version;
          src = ./.;
          # After a change in go.mod, nix build prints the new hash.
          vendorHash = "sha256-25mTJ8LJcvB/tA3kYM9TGufshBiAi2YnN/eRZRrGnSk=";
          ldflags = [
            "-w"
            "-s"
            "-X=main.version=${version}"
          ];
          meta = {
            description = "Publish mDNS CNAME records for this host through Avahi";
            homepage = "https://github.com/grishy/go-avahi-cname";
            license = pkgs.lib.licenses.mit;
            platforms = pkgs.lib.platforms.unix;
            mainProgram = "go-avahi-cname";
          };
        };

        # nix flake check builds checks only. This build fails on a stale vendorHash.
        checks.package = self.packages.${system}.default;

        devShells.default = pkgs.mkShell {
          inputsFrom = [ self.packages.${system}.default ];
          packages = with pkgs; [
            golangci-lint
            goreleaser
            nixfmt
          ];
        };

        formatter = pkgs.nixfmt;
      }
    );
}
