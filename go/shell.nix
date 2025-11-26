{ pkgs ? import <nixpkgs> {} }:

pkgs.mkShell {
    buildInputs = with pkgs; [
      go gopls delve
    ];
    env = {
      TEST="Hello there...";
      PROJ_HOME="~/code/dev/aoc/2024/go";
    };
    shellHook = ''
      alias home="cd $PROJ_HOME"
      cowsay $TEST
    '';
}
