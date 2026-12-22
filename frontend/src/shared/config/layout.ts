// Height of a phone tab bar, and the room a page keeps under itself for the bar
// and the phone's safe area. Anything else fixed to the bottom sits above it.
export const TAB_BAR_HEIGHT = 64;
export const TAB_BAR_ROOM = `calc(${TAB_BAR_HEIGHT}px + env(safe-area-inset-bottom))`;
