#!/usr/bin/env bash

trap 'kill $(jobs -p) 2>/dev/null; exit' INT TERM

(
  while true; do
    go build -o .build/mngfiles 2>&1 | sed 's/^/[rebuild] /' && pkill -f '.build/mngfiles'
    fswatch -1 --event AttributeModified -e ".*" -i "\\.go$" . || exit
  done
) >.build/mngfiles-rebuild.log 2>&1 &

sleep 1

# Functionality came from this article https://leg100.github.io/en/posts/building-bubbletea-programs/#3-live-reloada-tree-of-models
# my attempt to add the back-off functionality suggested

MIN_BACKOFF=1
MAX_BACKOFF=16
current_backoff=$MIN_BACKOFF
last_start_time=0
while true; do
  start_time=$(date +%s)

  if [ $((start_time - last_start_time)) -gt 5 ]; then
    current_backoff=$MIN_BACKOFF
  fi

  last_start_time=$start_time
  .build/mngfiles tui
  exit_code=$?

  end_time=$(date +%s)
  runtime=$((end_time - start_time))

  if [ $runtime -lt 2 ]; then
    echo "[hot-reload] App crashed after ${runtime}s, waiting ${current_backoff}s before restart..."
    sleep $current_backoff

    current_backoff=$((current_backoff * 2))
    if [ $current_backoff -gt $MAX_BACKOFF ]; then
      current_backoff=$MAX_BACKOFF
    fi
  else
    current_backoff=$MIN_BACKOFF
  fi

done
