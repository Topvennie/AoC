#!/bin/sh

day="$(printf '%02d' ${1##0})"

cd 2026 || 1

./prepare.sh $day
