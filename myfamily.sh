#!/bin/bash
curl -s https://acad.learn2earn.ng/assets/superhero/all.json | jq -r --argjson id "$HERO_ID" '.[] | select(.id == $id) | .connections.relatives | gsub("\n"; "\\n")'