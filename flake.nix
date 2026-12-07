{
  description = "Environment tracker darwin web service";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    let
      nixosModule =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          cfg = config.services.environment-tracker-darwin;
        in
        {
          options.services.environment-tracker-darwin = {
            enable = lib.mkEnableOption "Environment tracker darwin service";

            port = lib.mkOption {
              type = lib.types.port;
              default = 8001;
              description = "Port to listen on";
            };

            user = lib.mkOption {
              type = lib.types.str;
              default = "cody";
              description = "Existing OS user the service runs as";
            };

            database.name = lib.mkOption {
              type = lib.types.str;
              default = "darwin";
              description = "Postgres database (and role) name";
            };
          };

          config = lib.mkIf cfg.enable {
            services.postgresql = {
              enable = true;
              ensureDatabases = [ cfg.database.name ];
              ensureUsers = [
                {
                  name = cfg.database.name;
                  ensureDBOwnership = true; # requires role name == database name
                }
              ];
              # Let the OS user running the service log in as the DB role over
              # the unix socket, with no password.
              identMap = ''
                tracker-map ${cfg.user} ${cfg.database.name}
              '';
              authentication = lib.mkBefore ''
                local ${cfg.database.name} ${cfg.database.name} peer map=tracker-map
              '';
            };

            systemd.services.environment-tracker-darwin = {
              description = "Environment Tracker Darwin Service";
              wantedBy = [ "multi-user.target" ];
              after = [
                "network.target"
                "postgresql.service"
                "postgresql.target"
              ];
              requires = [ "postgresql.service" ];
              environment = {
                PORT = toString cfg.port;
                DATABASE_URL = "postgres:///${cfg.database.name}?host=/run/postgresql&user=${cfg.database.name}";
              };
              serviceConfig = {
                ExecStartPre = "${pkgs.postgresql}/bin/psql --host=/run/postgresql --username=${cfg.database.name} --dbname=${cfg.database.name} --set=ON_ERROR_STOP=1 --file=${./schema.sql}";
                ExecStart = "${
                  self.packages.${pkgs.stdenv.hostPlatform.system}.default
                }/bin/environment-tracker-darwin";
                Restart = "always";
                Type = "simple";
                # HOME is set from this user's passwd entry, so
                # os.UserHomeDir() resolves to /home/cody.
                User = cfg.user;
              };
            };
          };
        };
    in
    (flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "environment-tracker-darwin";
          version = "0.1.0";
          src = ./.;
          vendorHash = null;
        };

        apps.default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/environment-tracker-darwin";
        };
      }
    ))
    // {
      nixosModules.default = nixosModule;
    };
}
