/** `item_count` counts items directly in the place, `item_count_recursive` also those below it. */
export type LocationNode = { ID: string; Name: string; Icon?: string; children: LocationNode[]; item_count?: number; item_count_recursive?: number };
export type LocationRow = { id: string; name: string; icon: string; path: string; depth: number; hasKids: boolean };

/**
 * Tree rows in display order. Without a query only children of expanded nodes are listed;
 * with a query, every location whose full path contains all words is listed.
 */
export function locationRows(tree: LocationNode[], expanded: Set<string>, query = ""): LocationRow[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  const out: LocationRow[] = [];
  const walk = (nodes: LocationNode[], prefix: string, depth: number) => {
    for (const n of nodes) {
      const path = prefix + n.Name;
      if (words.every((w) => path.toLowerCase().includes(w))) {
        out.push({ id: n.ID, name: n.Name, icon: n.Icon ?? "", path, depth, hasKids: n.children.length > 0 });
      }
      if (words.length || expanded.has(n.ID)) walk(n.children, path + " / ", depth + 1);
    }
  };
  walk(tree, "", 0);
  return out;
}

/** Nodes from the root down to `id`, or [] if the id is not in the tree. */
export function locationChain(tree: LocationNode[], id: string): LocationNode[] {
  for (const n of tree) {
    if (n.ID === id) return [n];
    const below = locationChain(n.children, id);
    if (below.length) return [n, ...below];
  }
  return [];
}

/** Display text for a root-first location path: "Home › Shelf › Box". */
export const pathText = (path: { Name: string }[]) => path.map((p) => p.Name).join(" › ");
