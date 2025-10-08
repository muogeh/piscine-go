#!/bin/bash

# Check if HERO_ID is set
if [ -z "$HERO_ID" ]; then
  echo "HERO_ID is not set. Please export HERO_ID before running."
  exit 1
fi

# Fetch the JSON and extract relatives for the given HERO_ID
curl -s https://acad.learn2earn.ng/assets/superhero/all.json | \
jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .relatives' | \
sed 's/"//g'
