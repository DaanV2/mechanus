// Command embedclient copies the compiled web client into infrastructure/webclient/dist, so the next
// build of the server embeds it (see the webclient package).
//
// Usage (from server/, after `npm run build` in client/): go run ./scripts/embedclient
package main
