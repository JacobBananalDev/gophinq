{ pkgs }:

let
  pinTool = package: { owner, repo, version, sourceHash, vendorHash }:
    package.overrideAttrs (_: {
      inherit version vendorHash;
      src = pkgs.fetchFromGitHub {
        inherit owner repo;
        rev = "v${version}";
        hash = sourceHash;
      };
    });
in
{
  # Nixpkgs 26.05's gosec cannot analyze this Go 1.27 project.
  gosec = pinTool (pkgs.gosec.override { buildGoModule = pkgs.buildGo127Module; }) {
    owner = "securego";
    repo = "gosec";
    version = "2.30.0";
    sourceHash = "sha256-QoO+BdNFK3gPI4yES8hSGFwxAXLLj4QfBIAWxcR6HsE=";
    vendorHash = "sha256-OI84VCRAkKsVB9AMmf1n20toBDhSL64By0pxssXqwwI=";
  };

  # Match the module-pinned scanner and build it with the project's Go version.
  govulncheck = pinTool (pkgs.govulncheck.override { buildGoLatestModule = pkgs.buildGo127Module; }) {
    owner = "golang";
    repo = "vuln";
    version = "1.11.0";
    sourceHash = "sha256-4PnN2EiWoTaKhjTfb53apEKACj4Pn5Tpo24OWaXRuOo=";
    vendorHash = "sha256-5ynuZoQWrj/cS7k3XUCEXX6jx/k3lqdJzkzNs7qiEvA=";
  };

  # Match the module-pinned debugger and its Go 1.27 support.
  delve = pinTool (pkgs.delve.override { buildGoModule = pkgs.buildGo127Module; }) {
    owner = "go-delve";
    repo = "delve";
    version = "1.27.2";
    sourceHash = "sha256-vq8RSqSoPmDT/l6izYdM0a6SVJyaIbZ8gsXbgkFPaOw=";
    vendorHash = null;
  };
}
