#!/bin/bash

[ -z "$HERO_ID" ] && echo "HERO_ID environment variable is not set." && exit 1; relatives=$(curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq --arg hero_id "$HERO_ID" '.[] | select(.id == ($hero_id | tonumber))' | jq -r '.relatives'); [ "$relatives" = "null" ] && echo "No relatives information available for this superhero." && exit 0; echo "$relatives"
