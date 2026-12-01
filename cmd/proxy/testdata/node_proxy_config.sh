# Test-only extract of the Node localnet launcher configuration helpers.
# Source: xorewa/mx-chain-go f34a5b076b0f749b46cc1d9036c53f20aa8b6fca
# Source path: scripts/testnet/include/config.sh
# Source SHA-256: 1c2eb552b1de8fc5e4081d5015c162978c31f89b7cdf80af1b3ec2a6858e06d7
# Extracted lines 510-537 and 571-610; one whitespace-only line normalized.
# Keep this fixture in sync with the selected Node launcher source when it changes.
# Only inert file generation is exercised; expected geometry remains in the Go test.

copyProxyConfig() (
  cd "$TESTNETDIR" || exit

  cp -r "$PROXYDIR/config/apiConfig" ./proxy/config/ || exit
  cp "$PROXYDIR/config/config.toml" ./proxy/config/ || exit

  cp ./node/config/economics.toml ./proxy/config/ || exit
  cp ./node/config/external.toml ./proxy/config/ || exit
  cp ./node/config/walletKey.pem ./proxy/config || exit

  echo "Copied configuration for the Proxy."
)

updateProxyConfig() (
  cd "$TESTNETDIR/proxy/config" || exit
  cp config.toml config_edit.toml || exit

  # Truncate config.toml before the [[Observers]] list
  sed -i -n '/\[\[Observers\]\]/q;p' config_edit.toml || exit

  updateTOMLValue config_edit.toml "ServerPort" "$PORT_PROXY" || exit
  generateProxyObserverList config_edit.toml || exit

  cp config_edit.toml config.toml || exit
  rm config_edit.toml || exit

  echo "Updated configuration for the Proxy."
)

generateProxyObserverList() {
  OBSERVER_INDEX=0
  OUTPUTFILE=$!
  # Start Shard Observers
  (( max_shard_id=$SHARDCOUNT - 1 ))
  for SHARD in $(seq 0 1 $max_shard_id); do
    for _ in $(seq $SHARD_OBSERVERCOUNT); do
      (( PORT=$PORT_ORIGIN_OBSERVER_REST+$OBSERVER_INDEX))

      echo "[[Observers]]" >> config_edit.toml
      echo "   ShardId = $SHARD" >> config_edit.toml
      echo "   Address = \"http://127.0.0.1:$PORT\"" >> config_edit.toml
      echo ""$'\n' >> config_edit.toml

      (( OBSERVER_INDEX++ ))
    done
  done
  # Start Meta Observers
  for META_OBSERVER in $(seq $META_OBSERVERCOUNT); do
    (( PORT=$PORT_ORIGIN_OBSERVER_REST+$OBSERVER_INDEX ))

      echo "[[Observers]]" >> config_edit.toml
      echo "   ShardId = $METASHARD_ID" >> config_edit.toml
      echo "   Address = \"http://127.0.0.1:$PORT\"" >> config_edit.toml
      echo ""$'\n' >> config_edit.toml

      (( OBSERVER_INDEX++ ))
    done
}

updateTOMLValue() {
  local filename=$1
  local key=$2
  local value=$3

  local escaped_value
  escaped_value=$(printf "%q" "$value") || return

  sed -i "s,$key = .*\$,$key = $escaped_value," "$filename"
}
