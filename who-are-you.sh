#!/bin/bash

# Fetch JSON data and extract name using curl and jq
name=$(curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq -r '.[] | select(.id == 70) | .name')

# Print the name
echo ""$name""

