#!/bin/sh

current=50
count=0

for i in $(cat ./input.txt); do
  
  direction=$(echo $i | cut -c1-1)
  amount=${i#?}
  amount=$(($amount%100))

  if [ "$direction" = "L" ]; then
    current=$(( (current - amount + 100) % 100 ))
  else
    current=$(( (current + amount) % 100 ))
  fi

  [ "$current" -eq 0 ] && count=$((count + 1))

done

echo $count
