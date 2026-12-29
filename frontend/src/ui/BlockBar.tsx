import { memo, useLayoutEffect, useRef, useState } from 'react';

import Box from '@mui/material/Box';

import { sunken } from '../theme';

const BLOCK = 8;
const GAP = 4;

type BlockBarProps = {
  /** 0 to 1. */
  fill: number;
  height: number;
  failed?: boolean;
};

/**
 * The loading bar of CS 1.6: whole rectangles that appear one at a time. It is only a picture,
 * whoever shows it says the progress in words.
 */
export const BlockBar = memo(function BlockBar({ fill, height, failed = false }: BlockBarProps) {
  const well = useRef<HTMLSpanElement>(null);
  const [width, setWidth] = useState(0);

  useLayoutEffect(() => {
    const el = well.current;
    if (!el) {
      return;
    }

    const observer = new ResizeObserver(([entry]) => setWidth(Math.floor(entry.contentRect.width)));
    observer.observe(el);

    return () => observer.disconnect();
  }, []);

  // Whole pixel blocks of about BLOCK, the spare pixels spread over them: every gap is the same
  // and the last block ends at the edge.
  const count = width > 0 ? Math.max(1, Math.round((width + GAP) / (BLOCK + GAP))) : 0;
  const ink = width - (count - 1) * GAP;
  const edge = (i: number) => Math.floor((i * ink) / count);

  const lit = Math.floor(Math.min(1, Math.max(0, fill)) * count);

  return (
    <Box
      component="span"
      ref={well}
      aria-hidden
      data-blockbar
      data-count={count}
      sx={{
        display: 'flex',
        flex: 'none',
        gap: `${GAP}px`,
        height,
        p: '3px',
        overflow: 'hidden',
        bgcolor: 'well.main',
        boxShadow: sunken,
        outline: failed ? 1 : 0,
        outlineStyle: 'solid',
        outlineColor: 'error.main',
      }}
    >
      {Array.from({ length: count }, (_, i) => (
        <Box
          component="span"
          key={i}
          data-lit={i < lit || undefined}
          style={{ width: edge(i + 1) - edge(i) }}
          sx={{
            flex: 'none',
            bgcolor: failed ? 'error.main' : 'video.main',
            visibility: i < lit ? 'visible' : 'hidden',
          }}
        />
      ))}
    </Box>
  );
});
