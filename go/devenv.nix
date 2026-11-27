{ pkgs, lib, config, inputs, ... }:

{
  languages.go = {
    enable = true;
    version = "1.23.0";
  };
}
