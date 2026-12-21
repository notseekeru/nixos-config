{ lib, pkgs, ... }:

{
  imports = [
    ../../configuration.nix
    ./hardware-configuration.nix
    ../../modules/hyprland.nix
    ../../modules/greeter.nix
    ../../modules/pipewire.nix
    ../../modules/intel-gpu.nix
    ../../modules/networking.nix
    ../../modules/obs.nix
  ];

  modules.obs.enable = true;
  modules.obs.hardwareEncoder = "qsv_hevc";

  networking.hostName = "laptop";

  # ─── Tailscale (client mode) ───
  services.tailscale.enable = true;
  networking.interfaces.tailscale0.mtu = 1280;

  # ─── Bluetooth ───
  hardware.bluetooth.enable = true;
  services.blueman.enable = true;

  services.keyd = {
    enable = true;
    keyboards.default = {
      ids = [ "*" ];
      settings.main = {
        muhenkan = "space";
        henkan = "space";
      };
    };
  };

  powerManagement.resumeCommands = ''
    echo 2 > /sys/class/leds/tpacpi::kbd_backlight/brightness
  '';

  systemd.services.thinkpad-kbd-backlight = {
    description = "Enable ThinkPad keyboard backlight on boot";
    after = [ "systemd-backlight@leds:tpacpi::kbd_backlight.service" ];
    wantedBy = [ "multi-user.target" ];
    serviceConfig.Type = "oneshot";
    script = "echo 2 > /sys/class/leds/tpacpi::kbd_backlight/brightness";
  };

  # ─── SSH (tailscale0 only; openFirewall would expose 22 on every interface) ───
  services.openssh.enable = true;
  services.openssh.openFirewall = false;

  # Laptop GUI home-manager modules
  home-manager.users.seeker.imports = [
    ../../modules/hyprland-home.nix
    ../../modules/waybar
    ../../modules/kitty
  ];

  # Laptop-specific user packages (appended to base list from home.nix)
  home-manager.users.seeker.home.packages = lib.mkAfter (with pkgs; [
    nerd-fonts.geist-mono
    brave
    obsidian
  ]);
}
