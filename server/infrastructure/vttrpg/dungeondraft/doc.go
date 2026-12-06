// Package dungeondraft reads Dungeondraft's own map files (.dungeondraft_map), and the textures of an installed
// Dungeondraft. A map holds no image: it draws with textures from Dungeondraft's assets, which [Archive] reads
// from Dungeondraft.pck so they can be ported to the shared assets, and which a converted map refers to there.
package dungeondraft
