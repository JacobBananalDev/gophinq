{
  description = "Gophinq development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/30b364446a7aa3aeffd1995c318a599063e6d541";

  outputs = { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
    in
    {
      devShells = nixpkgs.lib.genAttrs systems (system:
        let
          pkgs = import nixpkgs { inherit system; };
          tools = import ./nix/dev-tools.nix { inherit pkgs; };
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go_1_27
              oils-for-unix
              git
              tools.gosec
              tools.govulncheck
              tools.delve
              gawk
              stdenv.cc
            ];

            shellHook = ''
              export GOPHINQ_DEV_SHELL_ROOT="$(pwd -P)"
              export GOTOOLCHAIN=local
              printf 'Gophinq development environment\n'
              go version
              printf 'Run ./run.ysh to list tasks.\n'
            '';
          };
        });
    };
}
