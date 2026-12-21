{
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    # Add Home Manager
    home-manager.url = "github:nix-community/home-manager";
    home-manager.inputs.nixpkgs.follows = "nixpkgs";

    # pi-coding-agent only: the main nixpkgs pin predates pi 1.0, and bumping it
    # would rebuild the system. Pinned to the nixpkgs commit that shipped 1.0.4.
    # Drop this input once nixpkgs is bumped past 2026-10-06.
    nixpkgs-pi.url = "github:nixos/nixpkgs/73e11bb9754652b05324c6f7270a1629cfb7be3d";

    # tailscale only: newer client without rebuilding the system from a bumped nixpkgs.
    nixpkgs-tailscale.url = "github:nixos/nixpkgs/23bf3288d87fd6d46b0f2ef6e7050b770839f5d6";
  };

  outputs = { nixpkgs, home-manager, nixpkgs-pi, nixpkgs-tailscale, ... }:
    let
      system = "x86_64-linux";
      sharedModules = [
        home-manager.nixosModules.home-manager
        {
          home-manager.useGlobalPkgs = true;
          home-manager.useUserPackages = true;
          home-manager.backupFileExtension = "backup";
          home-manager.users.seeker = import ./home.nix;
        }

        {
          # Desktop with NVIDIA GPU + Obsidian — unfree is necessary
          nixpkgs.config.allowUnfree = true;
        }

        {
          nixpkgs.overlays = [
            (final: prev: {
              pi-coding-agent = nixpkgs-pi.legacyPackages.${system}.pi-coding-agent;
              tailscale = nixpkgs-tailscale.legacyPackages.${system}.tailscale;
              tmux-repo = final.callPackage ./pkgs/tmux-repo { };
            })
          ];
        }
      ];
    in
    {
      packages.${system}.tmux-repo =
        nixpkgs.legacyPackages.${system}.callPackage ./pkgs/tmux-repo { };

      nixosConfigurations = {
        desktop = nixpkgs.lib.nixosSystem {
          inherit system;
          modules = [
            ./hosts/desktop/configuration.nix
          ] ++ sharedModules;
        };

        laptop = nixpkgs.lib.nixosSystem {
          inherit system;
          modules = [
            ./hosts/laptop/configuration.nix
          ] ++ sharedModules;
        };

        server = nixpkgs.lib.nixosSystem {
          inherit system;
          modules = [
            ./hosts/server/configuration.nix
          ] ++ sharedModules;
        };
      };
    };
}
