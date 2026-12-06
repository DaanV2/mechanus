// Command licenses writes the licences of every Go module compiled into the mechanus binary to a JSON file.
// The client's About page reads that file (served at /licenses/go.json) to list third-party licences.
//
// Usage (from server/): go run ./scripts/licenses -o ../client/build/licenses/go.json
package main
