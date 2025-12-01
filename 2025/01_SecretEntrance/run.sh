#!/bin/sh

current=50

for i in $(cat ./input.txt); do
  
  dir=$(echo $i | cut -c1-1)
  [ "$dir" = "L" ] && op="-" || op=""
  i=$op${i#?}
  echo $i
  current=$(($current+$op$i))
  #echo $current

done
