import Box from '@mui/material/Box';

type KillMarkProps = {
  /** CSS position of the kill on its time axis. */
  left: string;
  headshot: boolean;
  /** Pixels to move aside, see collisionOffsets. */
  offset?: number;
  height?: number;
  color?: string;
  headshotColor?: string;
  title?: string;
};

/** A kill on a time axis: a bar for a body kill, a diamond for a headshot. */
export function KillMark({
  left,
  headshot,
  offset = 0,
  height = 10,
  color = 'text.primary',
  headshotColor = 'kill.hs',
  title,
}: KillMarkProps) {
  return (
    <Box
      component="span"
      title={title}
      style={{ left: `calc(${left} + ${offset}px)` }}
      sx={{
        position: 'absolute',
        top: '50%',
        pointerEvents: title ? 'auto' : 'none',
        transform: headshot ? 'translate(-50%,-50%) rotate(45deg)' : 'translate(-50%,-50%)',
        width: headshot ? 7 : 2,
        height: headshot ? 7 : height,
        bgcolor: headshot ? headshotColor : color,
      }}
    />
  );
}

export function Diamond({ size = 6 }: { size?: number }) {
  return (
    <Box
      component="span"
      aria-hidden
      sx={{
        display: 'inline-block',
        flex: 'none',
        width: size,
        height: size,
        transform: 'rotate(45deg)',
        bgcolor: 'kill.hs',
      }}
    />
  );
}

/** A clip's number on the course: the same gold disc wherever the clip shows up. */
export function Disc({ n, size = 20 }: { n: number; size?: number }) {
  return (
    <Box
      component="span"
      sx={{
        display: 'inline-grid',
        placeItems: 'center',
        flex: 'none',
        width: size,
        height: size,
        borderRadius: '50%',
        bgcolor: 'video.main',
        color: 'video.ink',
        fontSize: '0.8125rem',
        fontWeight: 600,
        lineHeight: 1,
      }}
    >
      {n}
    </Box>
  );
}
