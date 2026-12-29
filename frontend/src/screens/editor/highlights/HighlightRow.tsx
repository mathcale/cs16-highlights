import { Fragment, memo, useEffect, useRef } from 'react';

import Box from '@mui/material/Box';
import ButtonBase from '@mui/material/ButtonBase';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import Add from '@mui/icons-material/Add';

import type {
  HighlightDTO,
  KillDTO,
} from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Disc } from '../../../ui/marks';
import { RhythmBar } from '../../../ui/RhythmBar';
import { WeaponChip } from '../../../ui/WeaponChip';

import { picked, raised, sunken } from '../../../theme';
import { clock, length } from '../../../format';
import { requestSeek, selectHighlight, toggleHighlight } from '../../../store';

type RowProps = {
  highlight: HighlightDTO;
  kills: KillDTO[];
  /** The clip number, 0 when not in the video. */
  n: number;
  seconds: number;
  selected: boolean;
  scale: number;
  roomy: boolean;
};

const gap = (kills: KillDTO[], i: number) => `+${length(kills[i].time - kills[i - 1].time)}`;

function Kills({ highlight, kills, roomy }: RowProps) {
  if (!roomy) {
    return (
      <Box component="span" sx={{ display: 'flex', alignItems: 'center', height: 18, minWidth: 0 }}>
        {kills.map((k, i) => (
          <Fragment key={i}>
            {i > 0 && (
              <Box
                component="span"
                sx={{ flex: 'none', px: '5px', fontSize: '0.75rem', color: 'text.secondary' }}
              >
                {gap(kills, i)}
              </Box>
            )}

            <WeaponChip tight weapon={k.weapon} headshot={k.headshot} />
          </Fragment>
        ))}
      </Box>
    );
  }

  return (
    <Box
      component="span"
      sx={{
        flex: 1,
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        my: 0.5,
      }}
    >
      {kills.map((k, i) => (
        <Box
          component="span"
          key={i}
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1,
            flex: '1 1 0',
            minHeight: 22,
            maxHeight: 40,
          }}
        >
          <Typography
            variant="caption"
            component="span"
            sx={{ width: 44, flex: 'none', color: 'text.secondary' }}
          >
            {i > 0 ? gap(kills, i) : length(Math.max(0, k.time - highlight.start))}
          </Typography>

          <WeaponChip weapon={k.weapon} headshot={k.headshot} />

          <Typography
            variant="caption"
            component="span"
            noWrap
            sx={{ ml: 'auto', minWidth: 0, color: 'text.secondary' }}
          >
            killed {k.victim || 'unknown'}
          </Typography>
        </Box>
      ))}
    </Box>
  );
}

export const HighlightRow = memo(function HighlightRow(props: RowProps) {
  const { highlight: h, kills, n, seconds, selected, scale, roomy } = props;
  const ref = useRef<HTMLLIElement>(null);

  useEffect(() => {
    if (selected) {
      ref.current?.scrollIntoView({ block: 'nearest' });
    }
  }, [selected]);

  return (
    <Box
      component="li"
      ref={ref}
      data-highlight={h.id}
      sx={{
        flex: roomy ? '1 1 0' : '1 0 auto',
        minHeight: roomy ? 'auto' : 45,
        display: 'flex',
        borderBottom: 1,
        borderColor: 'divider',
        bgcolor: selected ? 'well.row' : 'transparent',
        boxShadow: selected ? picked : 'none',
        '&:hover': { bgcolor: selected ? 'well.row' : 'action.hover' },
      }}
    >
      <Tooltip title={n ? 'Remove from the video' : 'Add to the video'} placement="right">
        <ButtonBase
          aria-label={`${n ? 'Remove' : 'Add'} ${h.title}, round ${h.round}`}
          aria-pressed={n > 0}
          onClick={(e) => toggleHighlight(h, e.timeStamp)}
          sx={{
            flex: 'none',
            alignSelf: roomy ? 'flex-start' : 'center',
            ml: 1,
            mt: roomy ? 1.25 : 0,
            width: 26,
            height: 26,
            borderRadius: n ? '50%' : '2px',
            boxShadow: n ? 'none' : raised,
            bgcolor: n ? 'transparent' : 'background.paper',
            '&:active': { boxShadow: sunken },
          }}
        >
          {n ? <Disc n={n} size={24} /> : <Add sx={{ fontSize: 18 }} />}
        </ButtonBase>
      </Tooltip>

      <ButtonBase
        aria-current={selected}
        onClick={() => {
          selectHighlight(h.id);
          requestSeek(h.start);
        }}
        sx={{
          flex: 1,
          minWidth: 0,
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'stretch',
          justifyContent: roomy ? 'flex-start' : 'center',
          textAlign: 'left',
          pl: 1,
          pr: 1.25,
          py: roomy ? 1.25 : 0,
        }}
      >
        <Box
          component="span"
          sx={{
            display: 'flex',
            alignItems: 'baseline',
            gap: 1,
            whiteSpace: 'nowrap',
            lineHeight: '18px',
          }}
        >
          <Typography variant="h2" component="span" noWrap>
            {h.title}
          </Typography>

          <Typography variant="caption" component="span" noWrap sx={{ color: 'text.secondary' }}>
            R{h.round} at {clock(h.start)}
          </Typography>

          <Typography variant="caption" component="span" sx={{ ml: 'auto', fontWeight: 600 }}>
            {length(seconds)}
          </Typography>

          <Typography
            variant="caption"
            component="span"
            sx={{ color: 'text.secondary', width: 52, flex: 'none', textAlign: 'right' }}
          >
            score {Math.round(h.score)}
          </Typography>
        </Box>

        <Kills {...props} />

        <RhythmBar
          start={h.start}
          end={h.end}
          kills={kills}
          scale={scale}
          added={n > 0}
          big={roomy}
        />

        {roomy && (
          <Box
            component="span"
            sx={{
              display: 'flex',
              justifyContent: 'space-between',
              fontSize: '0.75rem',
              color: 'text.secondary',
            }}
          >
            <span>0s</span>
            <span>{length(scale)}</span>
          </Box>
        )}
      </ButtonBase>
    </Box>
  );
});
