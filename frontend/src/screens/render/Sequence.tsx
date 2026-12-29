import { memo, useMemo } from 'react';

import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';

import type { KillDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { transitionMark } from '../../ui/transitions';
import { collisionOffsets, killsIn } from '../../ui/kills';
import { Disc, KillMark } from '../../ui/marks';
import { percent } from '../../ui/scale';

import { length } from '../../format';
import type { Clip, RenderJob } from '../../store';
import { sunken } from '../../theme';
import type { ClipProgress, ClipState } from './progress';

// Above this many clips the blocks get shorter so that the rows still fit the window.
const COMPACT_OVER = 8;

type FaceProps = {
  clip: Clip;
  n: number;
  kills: KillDTO[];
  compact: boolean;
  rendered: boolean;
};

/** What a block says, in the colours of one side of the fill edge. */
const Face = memo(function Face({ clip, n, kills, compact, rendered }: FaceProps) {
  const offsets = collisionOffsets(kills.map((k) => k.time));
  const ink = rendered ? 'video.ink' : undefined;
  const size = compact ? 20 : 28;

  return (
    <Box
      sx={{
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        gap: compact ? 0.5 : 2,
        px: compact ? 0.75 : 1.25,
        overflow: 'hidden',
        color: ink ?? 'text.primary',
        bgcolor: rendered ? 'video.main' : 'video.tint',
      }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center', gap: compact ? 0.75 : 1, minWidth: 0 }}>
        {rendered ? (
          <Box
            component="span"
            sx={{
              display: 'grid',
              placeItems: 'center',
              flex: 'none',
              width: size,
              height: size,
              borderRadius: '50%',
              bgcolor: 'video.ink',
              color: 'video.main',
              fontWeight: 600,
              lineHeight: 1,
            }}
          >
            {n}
          </Box>
        ) : (
          <Disc n={n} size={size} />
        )}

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
              color={ink}
              headshotColor={ink}
            />
          ))}
        </Box>
      </Box>
    </Box>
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

type BlockProps = Omit<FaceProps, 'rendered'> & ClipProgress;

const Block = memo(function Block({ fill, state, ...face }: BlockProps) {
  const failed = state === 'failed';
  const current = failed || state === 'rendering';

  return (
    <Box sx={{ flex: 1, minWidth: 0 }}>
      <Box
        data-state={state}
        sx={{
          position: 'relative',
          height: face.compact ? 68 : 144,
          border: failed ? 2 : 1,
          borderColor: failed ? 'error.main' : 'video.main',
          borderRadius: '2px',
          overflow: 'hidden',
        }}
      >
        {/* Two copies, each clipped to its side, keep the text readable across the edge. */}
        <Box style={{ clipPath: `inset(0 0 0 ${fill * 100}%)` }} sx={{ height: '100%' }}>
          <Face {...face} rendered={false} />
        </Box>

        <Box
          aria-hidden
          style={{ clipPath: `inset(0 ${(1 - fill) * 100}% 0 0)` }}
          sx={{ position: 'absolute', inset: 0 }}
        >
          <Face {...face} rendered />
        </Box>
      </Box>

      <Typography
        noWrap
        sx={{
          mt: 0.25,
          textAlign: 'center',
          fontSize: '0.75rem',
          fontWeight: current ? 600 : 400,
          color: failed ? 'error.main' : current ? 'text.primary' : 'text.secondary',
        }}
      >
        {stateLabel(state, fill)}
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
        height: compact ? 68 : 144,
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
  job: RenderJob;
  progress: ClipProgress[];
  kills: KillDTO[];
};

/** The video sequence as the progress bar: each block fills with gold as its clip renders. */
export function Sequence({ job, progress, kills }: SequenceProps) {
  const { clips } = job;
  const compact = clips.length > COMPACT_OVER;
  const basis = compact ? 136 : 180;
  const phase =
    job.state === 'done'
      ? 'done'
      : job.progress?.stage === 'join' && job.state !== 'failed'
        ? 'joining'
        : 'idle';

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
              fill={progress[i].fill}
              state={progress[i].state}
            />

            {!last && <Cut transition={clip.transition} compact={compact} phase={phase} />}
          </Box>
        );
      })}
    </Box>
  );
}
