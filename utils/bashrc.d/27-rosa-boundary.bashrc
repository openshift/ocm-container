# shellcheck shell=bash

if command -v rosa-boundary &>/dev/null && [ ! -f "${XDG_CONFIG_HOME:-$HOME/.config}/rosa-boundary/config.yaml" ]; then
    echo "rosa-boundary: No profile configured. Run:"
    echo "  rosa-boundary config init --name stage --account-id <ACCOUNT_ID> --region us-east-1 --project rosa-boundary --environment stage --ocm-url staging"
fi
