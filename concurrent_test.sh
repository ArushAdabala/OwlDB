#!/bin/bash

# Set the base URL for the OwlDB API
BASE_URL="http://localhost:3318/v1"

# Number of concurrent operations for both adding databases and adding documents
NUM_CONCURRENT_REQUESTS=10

# Function to add a database
add_database() {
  local db_name="db_$1"
  curl -X PUT "${BASE_URL}/${db_name}" -H "Content-Type: application/json" -d "{}" &
}

# Function to add a document to a specific database
add_document() {
  local db_name="db_$((RANDOM % NUM_CONCURRENT_REQUESTS))"
  local doc_name="doc_$1"
  curl -X PUT "${BASE_URL}/${db_name}/${doc_name}" -H "Content-Type: application/json" -d "{\"content\": \"Content for document $1\"}" &
}

# Add databases concurrently
for i in $(seq 1 $NUM_CONCURRENT_REQUESTS); do
  add_database $i
done

# Wait for all database requests to complete
wait
echo "Finished adding databases."

# Add documents concurrently
for i in $(seq 1 $NUM_CONCURRENT_REQUESTS); do
  add_document $i
done

# Wait for all document requests to complete
wait
echo "Finished adding documents."