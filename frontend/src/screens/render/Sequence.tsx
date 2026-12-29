import { memo, useMemo } from 'react';

import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';

import type { KillDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { BlockBar } from '../../ui/BlockBar';
import { transitionMark } from '../../ui/transitions';
import { collisionOffsets, killsIn } from '../../ui/kills';
import { Disc, KillMark } from '../../ui/marks';
import { percent } from '../../ui/scale';

import { length } from '../../format';
import type { Clip } from '../../store';
import { sunken } from '../../theme';
import type { ClipProgress, ClipState } from './progress';

// Above this many clips the blocks get shorter so that the rows still fit the window.
const COMPACT_OVER = 8;

const blockHeight = (compact: boolean) => (compact ? 80 : 120);

type FaceProps = {
  clip: Clip;
  n: number;
  kills: KillDTO[];
  compact: boolean;
};

/** What a block says about its clip, above the bar. */
const Face = memo(function Face({ clip, n, kills, compact }: FaceProps) {
  const offsets = collisionOffsets(kills.map((k) => k.time));

  return (
    <>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: compact ? 0.75 : 1, minWidth: 0 }}>
        <Disc n={n} size={compact ? 20 : 28} />

        <Typography
          variant="h2"
          component="span"
          noWrap
          title={clip.label}
          sx={{ fontSize: compact ? '0.8125rem' : '1rem' }}
        >
          {clip.label}
        </Typography>
      </Box>

      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
        <Typography component="span" sx={{ fontSize: compact ? '0.75rem' : '0.875rem' }}>
          {length(clip.end - clip.start)}
        </Typography>

        <Box component="span" sx={{ position: 'relative', flex: 1, height: 16, mr: 0.5 }}>
          {kills.map((k, i) => (
            <KillMark
              key={i}
              left={percent(k.time - clip.start, 0, clip.end - clip.start)}
              offset={offsets[i]}
              height={compact ? 10 : 16}
              headshot={k.headshot}
            />
          ))}
        </Box>
      </Box>
    </>
  );
});

function stateLabel(state: ClipState, fill: number): string {
  switch (state) {
    case 'rendered':
      return 'Rendered';
    case 'rendering':
      return `Rendering ${Math.round(fill * 100)}%`;
    case 'failed':
      return 'Failed';
    case 'skipped':
      return 'Not rendered';
    default:
      return 'Waiting';
  }
}

type BlockProps = FaceProps & {
  fill: number;
  /** Absent before the export starts. */
  state?: ClipState;
};

const Block = memo(function Block({ fill, state, ...face }: BlockProps) {
  const failed = state === 'failed';
  const current = failed || state === 'rendering';
  const { compact } = face;

  return (
    <Box sx={{ flex: 1, minWidth: 0 }}>
      <Box
        data-state={state}
        sx={{
          height: blockHeight(compact),
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'space-between',
          p: compact ? 0.75 : 1.25,
          border: 1,
          borderColor: failed ? 'error.main' : 'video.main',
          // A second line drawn inside, so the failed block's content does not move.
          boxShadow: failed ? 'inset 0 0 0 1px currentColor' : 'none',
          color: failed ? 'error.main' : 'text.primary',
          borderRadius: '2px',
          overflow: 'hidden',
          bgcolor: 'video.tint',
        }}
      >
        <Box sx={{ display: 'contents', color: 'text.primary' }}>
          <Face {...face} />
        </Box>
        <BlockBar fill={fill} height={compact ? 16 : 26} />
      </Box>

      <Typography
        noWrap
        sx={{
          mt: 0.25,
          visibility: state ? 'visible' : 'hidden',
          textAlign: 'center',
          fontSize: '0.75rem',
          fontWeight: current ? 600 : 400,
          color: failed ? 'error.main' : current ? 'text.primary' : 'text.secondary',
        }}
      >
        {state ? stateLabel(state, fill) : '\u00a0'}
      </Typography>
    </Box>
  );
});

type CutProps = { transition: string; compact: boolean; phase: 'idle' | 'joining' | 'done' };

const Cut = memo(function Cut({ transition, compact, phase }: CutProps) {
  const { label, Icon } = transitionMark(transition);

  return (
    <Box
      title={label}
      aria-label={`Transition: ${label}`}
      sx={{
        flex: 'none',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        gap: 0.25,
        width: compact ? 30 : 52,
        height: blockHeight(compact),
        mx: compact ? '2px' : '3px',
        border: 1,
        borderRadius: '2px',
        borderColor:
          phase === 'done' ? 'video.main' : phase === 'joining' ? 'text.primary' : 'divider',
        color:
          phase === 'done' ? 'video.main' : phase === 'joining' ? 'text.primary' : 'text.secondary',
        bgcolor: phase === 'joining' ? 'action.selected' : 'transparent',
        ...(phase === 'joining' && {
          animation: 'join 1.2s ease-in-out infinite alternate',
          '@keyframes join': { from: { opacity: 0.55 }, to: { opacity: 1 } },
          '@media (prefers-reduced-motion: reduce)': { animation: 'none' },
        }),
      }}
    >
      <Icon sx={{ fontSize: 20 }} />

      {!compact && (
        <Box component="span" sx={{ fontSize: '0.6875rem', textAlign: 'center', lineHeight: 1.2 }}>
          {label}
        </Box>
      )}
    </Box>
  );
});

type SequenceProps = {
  clips: Clip[];
  /** Absent before the export starts. */
  progress?: ClipProgress[];
  phase: CutProps['phase'];
  kills: KillDTO[];
};

/** The video sequence as the progress bar: each block loads as its clip renders. */
export function Sequence({ clips, progress, phase, kills }: SequenceProps) {
  const compact = clips.length > COMPACT_OVER;
  const basis = compact ? 136 : 180;
  const clipKills = useMemo(() => clips.map((c) => killsIn(kills, c.start, c.end)), [clips, kills]);

  return (
    <Box
      component="ol"
      aria-label="Clips in video order"
      sx={{
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'flex-start',
        rowGap: 0.75,
        m: 0,
        p: '8px 7px 4px',
        listStyle: 'none',
        bgcolor: 'well.main',
        boxShadow: sunken,
        // Keeps a short last row from stretching its blocks across the whole width.
        ...(compact && { '&::after': { content: '""', flex: '30 1 0' } }),
      }}
    >
      {clips.map((clip, i) => {
        const last = i === clips.length - 1;
        const cutWidth = last ? 0 : compact ? 34 : 58;

        return (
          <Box
            component="li"
            key={clip.id}
            style={{ flex: `${clip.end - clip.start} 1 ${basis + cutWidth}px` }}
            sx={{ display: 'flex', alignItems: 'flex-start', minWidth: 0 }}
          >
            <Block
              clip={clip}
              n={i + 1}
              kills={clipKills[i]}
              compact={compact}
              fill={progress?.[i].fill ?? 0}
              state={progress?.[i].state}
            />

            {!last && <Cut transition={clip.transition} compact={compact} phase={phase} />}
          </Box>
        );
      })}
    </Box>
  );
}
