{
  description = "Gensis - Project Templater, Written in Go";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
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
        pkgs = import nixpkgs { inherit system; };
        gensis-src = pkgs.callPackage ./nix/package.nix { };
      in
      {
        packages = {
          default = gensis-src;
          gensis = gensis-src;
        };
      }
    )
    // {
      overlays = {
        default = final: prev: {
          gensis = self.packages.${prev.stdenv.hostPlatform.system}.gensis-src;
        };
        gensis = self.overlays.default;
      };
    };
}
