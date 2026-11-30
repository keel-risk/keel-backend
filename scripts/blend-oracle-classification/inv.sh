#!/usr/bin/env bash
# usage: inv.sh <contract> <fn> [args...]
id=$1; fn=$2; shift 2
stellar contract invoke --id "$id" --send=no --rpc-url https://mainnet.sorobanrpc.com \
  --network-passphrase "Public Global Stellar Network ; September 2015" \
  --source-account GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7 -- "$fn" "$@" 2>&1
