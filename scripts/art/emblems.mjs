// abstract lane emblems: one silhouette per lane (hexagon / circle / diamond), the lane colour and a three-line glyph. Not any official logo.
const E = (c, fb, body) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none" stroke="var(--lane-${c},${fb})" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" role="img" aria-label="${c} lane">${body}</svg>`
const fill = (d, c, fb) => `<path d="${d}" fill="var(--lane-${c},${fb})" fill-opacity=".18"/>`
export const EMBLEMS = {
  rust: E('rust', '#ff7a3d', fill('M32 5l23 13v28L32 59 9 46V18z', 'rust', '#ff7a3d') + '<path d="M32 5l23 13v28L32 59 9 46V18z"/><path d="M21 25h22M21 33h22M26 41h12"/>'),
  go: E('go', '#2fd0e8', '<circle cx="36" cy="32" r="22" fill="var(--lane-go,#2fd0e8)" fill-opacity=".18"/><circle cx="36" cy="32" r="22"/><path d="M4 22h13M2 32h15M4 42h13M32 23l10 9-10 9"/>'),
  php: E('php', '#a78bfa', fill('M32 4l28 28-28 28L4 32z', 'php', '#a78bfa') + '<path d="M32 4l28 28-28 28L4 32z"/><path d="M23 25v14M32 20v24M41 25v14"/>'),
}
