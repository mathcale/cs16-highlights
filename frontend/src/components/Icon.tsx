import type { ReactNode } from 'react';

const ICONS = {
  play: <path d="M5 3l8 5-8 5z" />,
  pause: <path d="M5.5 3v10M10.5 3v10" />,
  check: <path d="M3 8.5l3.2 3.2L13 5" />,
  close: <path d="M4 4l8 8M12 4l-8 8" />,
  plus: <path d="M3 8h10M8 3v10" />,
  minus: <path d="M3 8h10" />,
  up: <path d="M4 10l4-4 4 4" />,
  down: <path d="M4 6l4 4 4-4" />,
  left: <path d="M10 4L6 8l4 4" />,
  right: <path d="M6 4l4 4-4 4" />,
  folder: <path d="M2 4.5h4l1.5 1.5H14v6.5H2z" />,
  rescan: <path d="M13 8a5 5 0 1 1-1.5-3.6M13 2.5v2.5h-2.5" />,
  search: (
    <>
      <circle cx="7" cy="7" r="4" />
      <path d="M10 10l3.5 3.5" />
    </>
  ),
  grid: (
    <>
      <rect x="2.5" y="2.5" width="4.5" height="4.5" />
      <rect x="9" y="2.5" width="4.5" height="4.5" />
      <rect x="2.5" y="9" width="4.5" height="4.5" />
      <rect x="9" y="9" width="4.5" height="4.5" />
    </>
  ),
  trash: <path d="M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.5 8.5h6l.5-8.5M7 7v4M9 7v4" />,
  volume: <path d="M2 6h3l4-3v10l-4-3H2z" />,
  warning: <path d="M8 2.5l6 10.5H2zM8 7v3M8 11.5v.01" />,
  external: <path d="M9 3h4v4M13 3L7.5 8.5M11 9v3.5H3.5V5H7" />,
  fit: <path d="M2.5 8h11M2.5 5.5v5M13.5 5.5v5M5.5 6.5L3.5 8l2 1.5M10.5 6.5l2 1.5-2 1.5" />,
  file: <path d="M4 2.5h5l3 3v8H4zM9 2.5v3h3" />,
} satisfies Record<string, ReactNode>;

export type IconName = keyof typeof ICONS;

export function Icon({ name, className }: { name: IconName; className?: string }) {
  return (
    <svg
      className={className ? `icon ${className}` : 'icon'}
      viewBox="0 0 16 16"
      aria-hidden="true"
    >
      {ICONS[name]}
    </svg>
  );
}
