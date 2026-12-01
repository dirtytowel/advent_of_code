#!/bin/sh

pt1=1
for i in $(sort input.txt | uniq -c | sort -rn | head -n3 | awk '{print $2}'); do
  pt1=$(( pt1 * i ))
done
echo $pt1

pt2=1
for i in $(sort input.txt | uniq -c | sort -rn | tail -n3 | awk '{print $2}'); do
  pt2=$(( pt2 * i ))
done
echo $pt2
