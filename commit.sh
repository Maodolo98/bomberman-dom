#!/bin/bash

# Check if a commit message is provided
if [ -z "$1" ]; then
    echo "Error: No commit message provided."
    echo "Usage: ./commit.sh 'Your commit message'"
    exit 1
fi

# Staging all changes
git add .

# Committing with the provided commit message
git commit -m "$1"


# Check if commit was successful
if [ $? -eq 0 ]; then
    echo "Commit successful."
    
    # Optionally push the commit (remove the comment if you want to enable pushing)
    # git push
else
    echo "Commit failed."
    exit 1
fi
