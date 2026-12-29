import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';

import type { KillDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { JoinStep } from './JoinStep';
import { Sequence } from './Sequence';

import { clock } from '../../format';
import { totalSeconds, useStore, type Clip } from '../../store';
import type { ClipProgress, JoinProgress } from './progress';

const NO_KILLS: KillDTO[] = [];

type FrameProps = {
  heading: string;
  title: string;
  titleTip?: string;
  map: string;
  clips: Clip[];
  /** Added to the line under the title. */
  preset?: string;
  /** The overall figure, absent where there is nothing running or finished. */
  percent?: number;
  progress?: ClipProgress[];
  join?: JoinProgress;
  children: React.ReactNode;
};

/** What every state of the export shares, so that it does not jump from one to the next. */
export function Frame(props: FrameProps) {
  const { heading, title, titleTip, map, clips, preset, percent, progress, join, children } = props;
  const kills = useStore((s) => {
    if (s.analysis.status !== 'ready') {
      return NO_KILLS;
    }

    return s.analysis.result.matches?.[s.matchIndex]?.kills ?? NO_KILLS;
  });
  const summary = [
    map === title ? '' : map,
    `${clips.length} ${clips.length === 1 ? 'clip' : 'clips'}`,
    clock(totalSeconds(clips)),
    preset ?? '',
  ];

  return (
    <Box
      sx={{
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        minWidth: 0,
        bgcolor: 'background.default',
        color: 'text.primary',
        typography: 'body2',
      }}
    >
      <Box
        component="header"
        sx={{
          flex: 'none',
          display: 'flex',
          alignItems: 'center',
          gap: 2,
          height: 44,
          px: 1.5,
          bgcolor: 'background.paper',
          borderBottom: 1,
          borderColor: 'divider',
        }}
      >
        <Typography variant="h1" sx={{ m: 0 }}>
          CS 1.6 Highlights
        </Typography>

        <Typography sx={{ color: 'text.secondary' }}>{heading}</Typography>
      </Box>

      <Box
        component="main"
        sx={{ flex: 1, minHeight: 0, overflow: 'auto', display: 'flex', px: 3, py: 2 }}
      >
        <Box sx={{ m: 'auto', width: '100%', maxWidth: 1600, minWidth: 0 }}>
          <Box sx={{ display: 'flex', alignItems: 'flex-end', gap: 3, mb: 2, minHeight: 76 }}>
            <Box sx={{ flex: 1, minWidth: 0, pb: 0.5 }}>
              <Typography
                component="h2"
                noWrap
                title={titleTip}
                sx={{ m: 0, fontSize: '1.5rem', fontWeight: 600 }}
              >
                {title}
              </Typography>

              <Typography sx={{ color: 'text.secondary', fontSize: '0.9375rem' }}>
                {summary.filter(Boolean).join(', ')}
              </Typography>
            </Box>

            {percent !== undefined && (
              <Typography
                role="progressbar"
                aria-label="Export progress"
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={percent}
                sx={{ fontSize: '5rem', lineHeight: 0.95, fontWeight: 600 }}
              >
                {percent}%
              </Typography>
            )}
          </Box>

          <Sequence
            clips={clips}
            progress={progress}
            phase={join?.state === 'done' ? 'done' : join?.state === 'joining' ? 'joining' : 'idle'}
            kills={kills}
          />

          <JoinStep clips={clips.length} join={join} />

          {/* Holds the usual footers, so the centred content does not move between them. */}
          <Box sx={{ mt: 2, minHeight: 76 }}>{children}</Box>
        </Box>
      </Box>
    </Box>
  );
}
