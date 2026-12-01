#!/bin/sh

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
sort "$@" | uniq -c | sort -rn > "$tmp"

func() {
  output=1
  for i in $($1 -n3 "$tmp" | awk '{print $2}'); do
    output=$(( output * i ))
  done
  echo $output
}

func head
func tail
