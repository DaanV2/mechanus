// Command embedclient copies the compiled web client into infrastructure/transport/http/web/dist, so the next
// build of the server embeds it (see the web package).
//
// Usage (from server/, after `npm run build` in client/): go run ./scripts/embedclient
package main
