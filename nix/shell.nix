{
  perSystem = {
    inputs',
    pkgs,
    ...
  }: {
    devShells.default = pkgs.mkShell {
      packages = with pkgs; [
        inputs'.devtools.packages.go
        gopls
        golangci-lint
        delve
        just
        git
        gh
        php
        phpPackages.composer
      ];

      env = {
        CGO_ENABLED = 0;
        GOTOOLCHAIN = "local";
      };
    };

    formatter = pkgs.alejandra;
  };
}
