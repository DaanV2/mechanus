/** A look as it is edited, sizes are in grid cells. */
export interface TokenLookDraft {
  name: string;
  asset: string;
  width: number;
  height: number;
}

/** An image a look can use. */
export interface TokenImage {
  /** What the look refers to it with */
  asset: string;
  name: string;
  /** Where to load it from, relative to the server */
  url: string;
}

/** Copies looks to edit, a size of 0 is one cell. */
export function draftLooks(looks: TokenLookDraft[]): TokenLookDraft[] {
  return looks.map(({ name, asset, width, height }) => ({
    name,
    asset,
    width: width || 1,
    height: height || 1
  }));
}

/** The looks to store, an emptied size field is one cell. */
export function savedLooks(looks: TokenLookDraft[]): TokenLookDraft[] {
  return looks.map((look) => ({
    name: look.name.trim(),
    asset: look.asset,
    width: Number(look.width) || 1,
    height: Number(look.height) || 1
  }));
}
