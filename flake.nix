{
  description = "convert various types into human readable format in go language";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = {
    nixpkgs,
    flake-utils,
    ...
  }:
    flake-utils.lib.eachDefaultSystem (system: let
      pkgs = import nixpkgs {inherit system;};
    in {
      devShells.default = pkgs.mkShell {
        nativeBuildInputs = with pkgs; [
          go
          gotools
          ginkgo
          gopls
          delve
        ];

        GOROOT = "${pkgs.go}/share/go";
        GOBIN = "${pkgs.go}/share/go/bin";
        # https://discourse.nixos.org/t/golang-delve-debugger-with-nix-flake-issue/22740
        hardeningDisable = ["all"];
      };
    });
}
