#!/bin/sh
output=1
for i in $(sort input.txt | uniq -c | sort -rn | head -n3 | awk '{print $2}'); do
  output=$(( output * i ))
done

echo $output
