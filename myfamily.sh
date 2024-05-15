
name=$(curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq -r --arg HERO_ID "$HERO_ID" '.[] | select(.id == ($HERO_ID | tonumber)) | .connections.relatives')


# Replace the newline character with comma + space
formatted_output=$(echo "$output" | tr '\n' ', ')

