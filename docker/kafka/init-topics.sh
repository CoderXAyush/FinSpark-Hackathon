#!/usr/bin/env bash
set -euo pipefail

BOOTSTRAP="${KAFKA_BOOTSTRAP_SERVERS:-kafka:9092}"
TOPIC="${KAFKA_EVENTS_TOPIC:-events}"
PARTITIONS="${KAFKA_EVENTS_PARTITIONS:-3}"
REPLICATION="${KAFKA_EVENTS_REPLICATION:-1}"

echo "Creating topic '${TOPIC}' on ${BOOTSTRAP} (partitions=${PARTITIONS}, replication=${REPLICATION})"

kafka-topics --create \
  --if-not-exists \
  --topic "${TOPIC}" \
  --bootstrap-server "${BOOTSTRAP}" \
  --partitions "${PARTITIONS}" \
  --replication-factor "${REPLICATION}"

echo "Kafka topic setup complete."
