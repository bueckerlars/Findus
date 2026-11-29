/** Location icons (24px grid, stroke). Keys must match domain.LocationIcons in the backend; "" is the default "place". */
export const PLACE_ICONS = {
  place: '<path d="M4 4h16v7H4zM4 15h16v5H4z"/><path d="M9 7.5h6"/>',
  house: '<path d="M4 11l8-7 8 7"/><path d="M6 10v10h12V10"/><path d="M10 20v-5h4v5"/>',
  room: '<path d="M6 21V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17M4 21h16"/><path d="M14.5 12.5h.01" stroke-width="2.6"/>',
  sofa: '<path d="M5 11V8a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v3"/><path d="M3 12a2 2 0 0 1 4 0v2h10v-2a2 2 0 0 1 4 0v5H3z"/><path d="M6 17v2M18 17v2"/>',
  bed: '<path d="M3 19V6M3 15h18v4M21 15v-3a3 3 0 0 0-3-3h-7v6"/><circle cx="7" cy="11.5" r="1.8"/>',
  kitchen: '<path d="M5 10h14v7a3 3 0 0 1-3 3H8a3 3 0 0 1-3-3z"/><path d="M3 10h2M19 10h2M9 6c0-1 1-1.5 1-2.5M14 6c0-1 1-1.5 1-2.5"/>',
  bath: '<path d="M3 12h18v3a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4z"/><path d="M6 12V6a2 2 0 0 1 4 0M7 19l-1 2M17 19l1 2"/>',
  desk: '<path d="M4 5h16v10H4z"/><path d="M9 20h6M12 15v5"/>',
  garage: '<path d="M4 17v-5l2-5h12l2 5v5z"/><path d="M4 12h16M7 17v2M17 17v2"/><path d="M8 14.5h.01M16 14.5h.01" stroke-width="2.4"/>',
  workshop: '<path d="M15 4a4.5 4.5 0 0 0-4 6l-7 7a1.8 1.8 0 0 0 3 3l7-7a4.5 4.5 0 0 0 6-4l-3 3-3-1-1-3z"/>',
  cellar: '<path d="M3 20h5v-4h4v-4h4V8h5"/><path d="M3 20h18"/>',
  attic: '<path d="M2.5 13L12 4l9.5 9"/><path d="M5 20v-7.5M19 20v-7.5M3 20h18"/><circle cx="12" cy="13" r="2.2"/>',
  garden: '<path d="M12 21v-9M8 21h8"/><path d="M12 12c0-4 2.5-6 7-6 0 4-2.5 6-7 6zM12 15c0-3-2-5-6-5 0 3 2 5 6 5z"/>',
  balcony: '<path d="M3 10h18M3 20h18M6 10v10M10 10v10M14 10v10M18 10v10"/><path d="M8 6a4 4 0 0 1 8 0"/>',
  wardrobe: '<path d="M5 3h14v18H5zM12 3v18"/><path d="M10 11v2M14 11v2M7 21v1M17 21v1"/>',
  shelf: '<path d="M4 4v16M20 4v16M4 9h16M4 15h16"/><path d="M7 9V6h3v3M13 15v-3h4v3"/>',
  drawer: '<path d="M4 4h16v16H4zM4 12h16"/><path d="M10 8h4M10 16h4"/>',
  box: '<path d="M3 8l3-4h12l3 4v12H3z"/><path d="M3 8h18M10 12h4"/>',
  crate: '<path d="M3 7h18v13H3z"/><path d="M3 11h18M3 15.5h18M7 7V5h10v2"/>',
  bag: '<path d="M4 8h16l-1 12H5z"/><path d="M9 11V6a3 3 0 0 1 6 0v5"/>',
  fridge: '<path d="M6 3h12v18H6zM6 10h12M9 6v1.5M9 13v3"/>',
  laundry: '<path d="M5 3h14v18H5zM5 7h14"/><circle cx="12" cy="14" r="4"/><path d="M8 5h.01M11 5h.01" stroke-width="2.4"/>',
  toy: '<path d="M4 13h7v7H4zM13 13h7v7h-7zM8.5 6h7v7h-7z"/>',
  bin: '<path d="M3 6h18v4H3z"/><path d="M5 10l1 10h12l1-10M10 14h4"/>',
} as const;

export type PlaceIconKey = keyof typeof PLACE_ICONS;
export const PLACE_ICON_KEYS = Object.keys(PLACE_ICONS) as PlaceIconKey[];

export function placeIconMarkup(key?: string | null): string {
  return PLACE_ICONS[(key && key in PLACE_ICONS ? key : "place") as PlaceIconKey];
}

const HINTS: [PlaceIconKey, RegExp][] = [
  ["cellar", /keller|cellar|basement/i],
  ["kitchen", /küche|kueche|kitchen|vorrat|pantry/i],
  ["garage", /garage|auto|carport|car\b/i],
  ["crate", /kiste|crate/i],
  ["box", /karton|box|schachtel/i],
  ["shelf", /regal|shelf/i],
  ["sofa", /wohnzimmer|living|sofa|couch/i],
  ["bed", /schlafzimmer|bedroom|bett/i],
  ["bath", /bad\b|badezimmer|bath|wc|toilette/i],
  ["desk", /büro|buero|office|arbeitszimmer|schreibtisch|desk/i],
  ["workshop", /werkstatt|workshop|werkzeug|tool/i],
  ["attic", /dachboden|speicher|attic|loft/i],
  ["garden", /garten|garden|gewächshaus|terrasse/i],
  ["balcony", /balkon|balcony/i],
  ["wardrobe", /schrank|kleider|wardrobe|closet|cabinet/i],
  ["drawer", /schublade|kommode|drawer/i],
  ["bag", /tasche|koffer|rucksack|bag|suitcase/i],
  ["fridge", /kühl|kuehl|gefrier|fridge|freezer/i],
  ["laundry", /wasch|laundry|hauswirtschaft|trockner/i],
  ["toy", /kinder|spiel|toy|kids/i],
  ["bin", /box|behälter|behaelter|bin\b|container|wanne/i],
  ["house", /haus|wohnung|house|apartment|flat/i],
  ["room", /zimmer|raum|flur|diele|room|hall/i],
];

/** Icon key suggested by a location name, or "" when nothing matches. */
export function suggestPlaceIcon(name: string): "" | PlaceIconKey {
  const n = name.trim();
  return n ? (HINTS.find(([, re]) => re.test(n))?.[0] ?? "") : "";
}
