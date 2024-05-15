# Use jq with interpolated HERO_ID variable
name=$(curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq -r --arg HERO_ID "$HERO_ID" '.[] | select(.id == ($HERO_ID | tonumber)) | .connections.relatives')

# Print the name
echo "$name"
