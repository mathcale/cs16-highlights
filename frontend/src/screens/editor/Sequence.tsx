import { Fragment, memo, useCallback, useEffect, useRef, useState } from 'react';

import Box from '@mui/material/Box';
import ButtonBase from '@mui/material/ButtonBase';
import Typography from '@mui/material/Typography';

import type {
  KillDTO,
  MatchResult,
} from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { collisionOffsets, killsIn } from '../../ui/kills';
import { Disc, KillMark } from '../../ui/marks';
import { percent } from '../../ui/scale';

import { picked, raised, sunken } from '../../theme';
import { clock, length } from '../../format';
import {
  moveClip,
  reorderClip,
  requestSeek,
  selectClip,
  totalSeconds,
  useStore,
} from '../../store';
import type { Clip } from '../../store';
import { followPointer } from './drag';
import { cutName, transitionIcon } from './transitionIcons';

/** Above this many clips the cuts shrink to their icon. */
const MANY = 8;
const DRAG_PX = 4;
const BLOCK_MIN_PX = 40;
// Cut blocks with their margins.
const CUT_PX = 68;
const CUT_SMALL_PX = 28;
// A block keeps room for its whole name while the row has it for all of them.
const NAME_BASE_PX = 42;
const NAME_CHAR_PX = 7.6;
const NAME_MAX_PX = 180;

/* As a block narrows the name goes first, then the length and kills. The number never goes. */
const NO_NAME = '@container (max-width: 76px)';
const NO_REST = '@container (max-width: 50px)';

type BlockProps = {
  clip: Clip;
  number: number;
  kills: KillDTO[];
  selected: boolean;
  minWidth: number;
  onDrag: (e: React.PointerEvent<HTMLButtonElement>, index: number) => void;
  dragged: React.RefObject<boolean>;
};

const Block = memo(function Block(props: BlockProps) {
  const { clip, number, kills, selected, minWidth, onDrag, dragged } = props;
  const ref = useRef<HTMLButtonElement>(null);
  const seconds = clip.end - clip.start;
  const inside = killsIn(kills, clip.start, clip.end);
  const offsets = collisionOffsets(inside.map((k) => k.time));

  useEffect(() => {
    if (selected) {
      ref.current?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    }
  }, [selected, number]);

  return (
    <ButtonBase
      ref={ref}
      data-clip={clip.id}
      title={`${clip.label}, ${length(seconds)}, from ${clock(clip.start)}. Drag to reorder.`}
      aria-label={`Clip ${number}: ${clip.label}, ${length(seconds)}`}
      aria-pressed={selected}
      onPointerDown={(e) => onDrag(e, number - 1)}
      onClick={() => {
        if (!dragged.current) {
          selectClip(clip.id);
          requestSeek(clip.start);
        }
      }}
      onKeyDown={(e) => {
        if (e.altKey && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
          e.preventDefault();
          moveClip(clip.id, e.key === 'ArrowLeft' ? -1 : 1);
        }
      }}
      // Flex follows the clip's length, so it is not a style class.
      style={{ flex: `${seconds} 1 0px`, minWidth }}
      sx={{
        height: 50,
        containerType: 'inline-size',
        display: 'block',
        textAlign: 'left',
        overflow: 'hidden',
        bgcolor: selected ? 'well.row' : 'video.tint',
        border: 1,
        borderColor: 'video.main',
        borderRadius: '2px',
        boxShadow: selected ? picked : 'none',
        outline: selected ? '1px solid' : 'none',
        outlineColor: 'text.primary',
        touchAction: 'none',
      }}
    >
      <Box
        component="span"
        sx={{
          display: 'flex',
          flexDirection: 'column',
          gap: '2px',
          px: 0.75,
          [NO_REST]: { alignItems: 'center', px: 0 },
        }}
      >
        <Box
          component="span"
          sx={{ display: 'flex', alignItems: 'center', gap: 0.75, minWidth: 0, height: 20 }}
        >
          <Disc n={number} />

          <Typography
            variant="h2"
            component="span"
            noWrap
            sx={{ minWidth: 0, [NO_NAME]: { display: 'none' } }}
          >
            {clip.label}
          </Typography>
        </Box>

        <Box
          component="span"
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1,
            height: 18,
            [NO_REST]: { display: 'none' },
          }}
        >
          <Typography variant="caption" component="span" sx={{ flex: 'none' }}>
            {length(seconds)}
          </Typography>

          <Box
            component="span"
            sx={{ position: 'relative', flex: 1, height: 10, [NO_NAME]: { display: 'none' } }}
          >
            {inside.map((k, i) => (
              <KillMark
                key={i}
                height={8}
                offset={offsets[i]}
                headshot={k.headshot}
                left={percent(k.time, clip.start, clip.end)}
              />
            ))}
          </Box>
        </Box>
      </Box>
    </ButtonBase>
  );
});

function Cut({
  clip,
  number,
  on,
  small,
}: {
  clip: Clip;
  number: number;
  on: boolean;
  small: boolean;
}) {
  const Icon = transitionIcon(clip.transition);
  const name = cutName(clip.transition);
  const detail = clip.transition === 'none' ? name : `${name}, ${length(clip.transitionDuration)}`;

  return (
    <ButtonBase
      data-cut={clip.id}
      title={detail}
      aria-label={`Transition after clip ${number}: ${name}`}
      aria-pressed={on}
      onClick={() => selectClip(clip.id, true)}
      sx={{
        flex: 'none',
        width: small ? 24 : 62,
        height: 50,
        mx: small ? '2px' : '3px',
        flexDirection: 'column',
        justifyContent: 'center',
        borderRadius: '2px',
        bgcolor: on ? 'well.row' : 'background.paper',
        boxShadow: on ? picked : raised,
        '&:hover': { bgcolor: 'well.row' },
        '&:active': { boxShadow: sunken },
      }}
    >
      <Icon sx={{ fontSize: 17 }} />

      {!small && (
        <Box
          component="span"
          sx={{ fontSize: '0.75rem', lineHeight: '16px', whiteSpace: 'nowrap' }}
        >
          {name}
        </Box>
      )}
    </ButtonBase>
  );
}

/** Tracks which sides of a scrolling row have more to show. */
function useOverflow(ref: React.RefObject<HTMLDivElement | null>, count: number) {
  const [more, setMore] = useState({ left: false, right: false });
  const [width, setWidth] = useState(0);

  const measure = useCallback(() => {
    const el = ref.current;
    if (!el) {
      return;
    }

    const left = el.scrollLeft > 1;
    const right = el.scrollLeft + el.clientWidth < el.scrollWidth - 1;
    setMore((m) => (m.left === left && m.right === right ? m : { left, right }));
  }, [ref]);

  useEffect(() => {
    const el = ref.current;
    if (!el) {
      return;
    }

    const observer = new ResizeObserver(([entry]) => {
      setWidth(entry.contentRect.width);
      measure();
    });
    observer.observe(el);
    measure();

    return () => observer.disconnect();
  }, [ref, measure, count]);

  return { more, width, measure };
}

const edge = (side: 'left' | 'right') =>
  ({
    position: 'absolute',
    top: 1,
    bottom: 1,
    [side]: 1,
    width: 28,
    pointerEvents: 'none',
    background: `linear-gradient(to ${side === 'left' ? 'right' : 'left'}, #000c, transparent)`,
  }) as const;

export function Sequence({ match }: { match: MatchResult }) {
  const clips = useStore((s) => s.clips);
  const selectedId = useStore((s) => s.selectedClipId);
  const cutSelected = useStore((s) => s.cutSelected);
  const total = useStore((s) => totalSeconds(s.clips));
  const row = useRef<HTMLDivElement>(null);
  const dropLine = useRef<HTMLDivElement>(null);
  const dragged = useRef(false);
  const { more, width, measure } = useOverflow(row, clips.length);
  const small = clips.length > MANY;
  const names = clips.map((c) =>
    Math.min(NAME_MAX_PX, NAME_BASE_PX + c.label.length * NAME_CHAR_PX),
  );
  const cuts = (small ? CUT_SMALL_PX : CUT_PX) * (clips.length - 1);
  const named = !small && names.reduce((sum, w) => sum + w, cuts) <= width;

  const onDrag = useCallback((e: React.PointerEvent<HTMLButtonElement>, index: number) => {
    dragged.current = false;

    if (e.button !== 0) {
      return;
    }

    const block = e.currentTarget;
    const blocks = [...row.current!.querySelectorAll<HTMLElement>('[data-clip]')];
    const boxes = blocks.map((b) => b.getBoundingClientRect());
    const x0 = e.clientX;
    let to = index;

    followPointer(
      e,
      (ev) => {
        const dx = ev.clientX - x0;
        if (!dragged.current && Math.abs(dx) < DRAG_PX) {
          return;
        }

        dragged.current = true;
        const centre = boxes[index].left + boxes[index].width / 2 + dx;
        to = boxes.reduce(
          (n, box, i) => (i !== index && box.left + box.width / 2 < centre ? n + 1 : n),
          0,
        );
        block.style.transform = `translateX(${dx}px)`;
        block.style.zIndex = '1';

        const line = dropLine.current!;
        const target = blocks[to];
        const after = to > index ? target.offsetWidth : 0;
        line.style.display = 'block';
        line.style.left = `${target.offsetLeft + after - (to === index ? dx : 0) - 1}px`;
      },
      () => {
        block.style.transform = '';
        block.style.zIndex = '';
        dropLine.current!.style.display = 'none';

        if (dragged.current) {
          reorderClip(block.dataset.clip!, to);
        }
      },
    );
  }, []);

  return (
    <Box
      component="section"
      aria-label="Video"
      sx={{
        flex: 'none',
        display: 'flex',
        gap: 1,
        height: 70,
        p: '4px 6px 6px',
        borderTop: 1,
        borderColor: 'divider',
        bgcolor: 'background.paper',
      }}
    >
      <Box sx={{ width: 92, flex: 'none', alignSelf: 'center', pl: 0.5 }}>
        <Typography variant="h2">Video {clock(total)}</Typography>

        <Typography variant="caption" sx={{ color: 'text.secondary' }}>
          {clips.length} {clips.length === 1 ? 'clip' : 'clips'}
        </Typography>
      </Box>

      <Box
        sx={{
          position: 'relative',
          flex: 1,
          minWidth: 0,
          bgcolor: 'well.main',
          boxShadow: sunken,
        }}
      >
        <Box
          ref={row}
          data-testid="sequence"
          onScroll={measure}
          sx={{
            position: 'relative',
            height: '100%',
            display: 'flex',
            alignItems: 'center',
            overflowX: 'auto',
            overflowY: 'hidden',
            px: '3px',
            scrollbarWidth: 'thin',
          }}
        >
          {clips.length === 0 && (
            <Typography sx={{ color: 'text.secondary', px: 1 }}>
              {(match.highlights?.length ?? 0) === 0
                ? 'The video is empty. Add clip cuts the first one at the playhead.'
                : 'The video is empty. Add highlights with the plus buttons in the list.'}
            </Typography>
          )}

          {clips.map((c, i) => (
            <Fragment key={c.id}>
              <Block
                clip={c}
                number={i + 1}
                kills={match.kills ?? NO_KILLS}
                selected={c.id === selectedId && (!cutSelected || i === clips.length - 1)}
                minWidth={named ? names[i] : BLOCK_MIN_PX}
                onDrag={onDrag}
                dragged={dragged}
              />

              {i < clips.length - 1 && (
                <Cut
                  clip={c}
                  number={i + 1}
                  on={cutSelected && c.id === selectedId}
                  small={small}
                />
              )}
            </Fragment>
          ))}

          <Box
            ref={dropLine}
            aria-hidden
            sx={{
              display: 'none',
              position: 'absolute',
              top: 4,
              bottom: 4,
              width: '2px',
              bgcolor: 'common.white',
              zIndex: 2,
            }}
          />
        </Box>

        {more.left && <Box aria-hidden data-testid="more-left" sx={edge('left')} />}
        {more.right && <Box aria-hidden data-testid="more-right" sx={edge('right')} />}
      </Box>
    </Box>
  );
}

const NO_KILLS: KillDTO[] = [];
