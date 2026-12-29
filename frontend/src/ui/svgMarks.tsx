import { useTheme } from '@mui/material/styles';

// The marks of the course drawing, shared with its legend so they cannot drift apart.

export function SvgKill({ x, y }: { x: number; y: number }) {
  const { palette } = useTheme().vars;

  return <circle cx={x} cy={y} r={2.25} style={{ fill: palette.text.primary }} />;
}

export function SvgHeadshot({ x, y }: { x: number; y: number }) {
  const { palette } = useTheme().vars;

  return <path d={`M${x} ${y - 5}l4.5 5-4.5 5-4.5-5z`} style={{ fill: palette.kill.hs }} />;
}

/** A highlight that is not in the video. */
export function SvgRing({ x, y, r }: { x: number; y: number; r: number }) {
  const { palette } = useTheme().vars;

  return (
    <circle
      cx={x}
      cy={y}
      r={r}
      strokeWidth={1.5}
      style={{ fill: palette.well.main, stroke: palette.text.primary }}
    />
  );
}

/** A highlight in the video, numbered with its clip when `n` is given. */
export function SvgDisc({ x, y, r, n }: { x: number; y: number; r: number; n?: number }) {
  const { palette } = useTheme().vars;

  return (
    <>
      <circle cx={x} cy={y} r={r} style={{ fill: palette.video.main }} />

      {n !== undefined && (
        <text
          x={x}
          y={y + 4.5}
          textAnchor="middle"
          fontSize={13}
          fontWeight={600}
          style={{ fill: palette.video.ink }}
        >
          {n}
        </text>
      )}
    </>
  );
}
