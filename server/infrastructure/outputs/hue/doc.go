// Package hue is the Philips Hue integration: a light provider for the lights, rooms, zones and entertainment areas of
// one Hue bridge, over its CLIP v2 API (through the client of openhue-go).
//
// Rooms and zones are told what to do with a single command to their grouped light. An entertainment area has no
// grouped light, its lights are told one by one. Streaming to an area is not supported.
package hue
