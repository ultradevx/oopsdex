{
  description = "Finds security problems in your code and signs of malware, and explains errors";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;
      systems = [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ];
      # The day and the commit. A flake can't know the version of a release.
      day = builtins.substring 0 8 self.lastModifiedDate;
      version = "nix-${day}-${self.shortRev or "changed"}";
    in
    {
      packages = lib.genAttrs systems (system:
        let pkgs = nixpkgs.legacyPackages.${system}; in {
          default = pkgs.buildGoModule {
            pname = "oopsdex";
            inherit version;
            # Only what the program needs, so a change of a document doesn't build it again.
            src = lib.fileset.toSource {
              root = ./.;
              fileset = lib.fileset.unions [ ./go.mod ./go.sum ./main.go ./handbook ./internal ];
            };
            # It changes with the packages in go.mod. "nix build" then says the new one.
            vendorHash = "sha256-yn8rf+RZxzhd3fsTTC08Ma2RobgrVkU9rQ5VPLIF63g=";
            env.CGO_ENABLED = 0;
            ldflags = [ "-s" "-w" "-X main.version=${version}" ];
            doCheck = false; # ci.yml runs the tests, on every system

            nativeBuildInputs = [ pkgs.installShellFiles ];
            postInstall = ''
              # zsh reads the file at the first Tab, as the function _oopsdex. So it must also call it.
              { echo "#compdef oopsdex"; $out/bin/oopsdex completion zsh; echo '_oopsdex "$@"'; } > _oopsdex
              installShellCompletion --cmd oopsdex --zsh _oopsdex \
                --bash <($out/bin/oopsdex completion bash) --fish <($out/bin/oopsdex completion fish)
            '';

            meta = {
              description = "Finds security problems in your code and signs of malware, and explains errors";
              homepage = "https://oopsdex.ultradevx.dev";
              license = lib.licenses.mit;
              mainProgram = "oopsdex";
            };
          };
        });
    };
}
