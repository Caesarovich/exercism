{ pkgs, lib, config, inputs, ... }:

{
  packages = [ pkgs.python313Packages.pytest ];
  languages.python.enable = true;
}
