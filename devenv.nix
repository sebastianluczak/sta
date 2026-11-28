{
  pkgs,
  lib,
  config,
  inputs,
  ...
}:

{
  packages = [ pkgs.git pkgs.go-task pkgs.nodejs_24 ];
  languages.go.enable = true;

  # https://devenv.sh/basics/
  enterShell = ''
    ${lib.optionalString pkgs.stdenv.hostPlatform.isLinux ''
      export LD_LIBRARY_PATH="${lib.makeLibraryPath [
        pkgs.libGL
        pkgs.mesa
        pkgs.libx11
        pkgs.libxcursor
        pkgs.libxext
        pkgs.libxi
        pkgs.libxinerama
        pkgs.libxrandr
        pkgs.libxrender
      ]}''${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
    ''}
  '';
}
