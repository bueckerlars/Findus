/** Stable category colour class (c1..c6) for an id or name, so one item or place keeps its tint everywhere. */
export function colorClass(key: string): string {
  let h = 0;
  for (let i = 0; i < key.length; i++) h = (h * 31 + key.charCodeAt(i)) >>> 0;
  return "c" + ((h % 6) + 1);
}
