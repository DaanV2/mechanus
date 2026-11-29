/** Parses a stored value as JSON, null when there is none or when it can't be read */
export function parseJson<T>(text: string | null, source: string): T | null {
  if (!text) return null;

  try {
    return JSON.parse(text) as T;
  } catch (e) {
    console.error(`couldn't read ${source}`, e);
  }

  return null;
}
