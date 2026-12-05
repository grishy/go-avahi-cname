{
  description = "Development shell for go-avahi-cname";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  # nixpkgs packages the tool (pkgs.go-avahi-cname). This flake gives only the dev shell.
  outputs =
    { nixpkgs, flake-utils, ... }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go_1_27
            golangci-lint
            goreleaser
            nixfmt
          ];
        };

        formatter = pkgs.nixfmt;
      }
    );
}
