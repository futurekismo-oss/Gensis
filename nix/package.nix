{
  buildGoModule,
  lib,
}:
buildGoModule {
  pname = "gensis";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  modRoot = "src";
  
  vendorHash = "sha256-qTI3lw5g6XrTwswajDqWHuputqcM07AJboX27YuFCWk=";
  env.GOWORK = "off";

  ldflags = [
    "-s"
    "-w"
  ];

  meta = {
    description = "A project templater written in Go";
    homepage = "https://github.com/futurekismo-oss/gensis";
    license = with lib.licenses; [
      mit
    ];
    mainProgram = "gensis";
    platforms = lib.platforms.linux;
  };
}
