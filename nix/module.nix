self:
{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  cfg = config.services.go-avahi-cname;
in
{
  options.services.go-avahi-cname = {
    enable = lib.mkEnableOption "go-avahi-cname, which publishes mDNS CNAME records through Avahi";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = lib.literalExpression "go-avahi-cname.packages.\${system}.default";
      description = "The go-avahi-cname package to use.";
    };

    args = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ "subdomain" ];
      example = [
        "cname"
        "git"
        "photos"
      ];
      description = "The command and its options. Run `go-avahi-cname --help` to see them.";
    };
  };

  config = lib.mkIf cfg.enable {
    # The tool adds records through D-Bus as a user. Avahi on NixOS refuses this by default.
    # NixOS 25.11 has only the publish options. Later versions replace them with settings.
    services.avahi = {
      enable = true;
    }
    // (
      if options.services.avahi ? settings then
        {
          settings.publish = {
            disable-publishing = false;
            disable-user-service-publishing = false;
            publish-addresses = true;
          };
        }
      else
        {
          publish.enable = true;
          publish.userServices = true;
        }
    );

    # Not DynamicUser: dbus-daemon rejects dynamic users.
    users.users.go-avahi-cname = {
      isSystemUser = true;
      group = "go-avahi-cname";
    };
    users.groups.go-avahi-cname = { };

    systemd.services.go-avahi-cname = {
      description = "Publish mDNS CNAME records with Avahi";
      requires = [ "avahi-daemon.service" ];
      after = [ "avahi-daemon.service" ];
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        ExecStart = "${lib.getExe cfg.package} ${lib.escapeShellArgs cfg.args}";
        Restart = "on-failure";
        RestartSec = 5;
        User = "go-avahi-cname";
        Group = "go-avahi-cname";
      };
    };
  };
}
