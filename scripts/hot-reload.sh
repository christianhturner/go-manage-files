#!/usr/bin/env bash

trap 'kill $(jobs -p) 2>/dev/null; exit' INT TERM

(
  while true; do
    go build -o .build/mngfiles 2>&1 | sed 's/^/[rebuild] /' && pkill -f '.build/mngfiles'
    fswatch -1 --event AttributeModified -e ".*" -i "\\.go$" . || exit
  done
) >.build/mngfiles-rebuild.log 2>&1 &

sleep 1
while true; do
  .build/mngfiles tui
done
