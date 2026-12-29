import { memo, useMemo } from 'react';

import { useTheme } from '@mui/material/styles';
import Tooltip from '@mui/material/Tooltip';

import type {
  KillDTO,
  MatchResult,
  RoundDTO,
} from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { killsIn } from '../../../ui/kills';
import { SvgDisc, SvgHeadshot, SvgKill, SvgRing } from '../../../ui/svgMarks';
import { winnerColor } from '../../../ui/team';

import { clock, clockFine, length, weaponName } from '../../../format';
import { requestSeek, selectClip, selectHighlight, toggleHighlight } from '../../../store';
import { courseNodes, placeNodes, type Placed } from './nodes';
import type { Clip } from '../../../store';

export const COURSE_HEIGHT = 80;
const BAND_Y = 49;
const BAND_H = 16;
const KILL_Y = 73;

const Rounds = memo(function Rounds({
  rounds,
  width,
  duration,
}: {
  rounds: RoundDTO[];
  width: number;
  duration: number;
}) {
  const { palette } = useTheme().vars;
  const x = (t: number) => (t / duration) * width;
  const fills = {
    'team.ct': palette.team.ct,
    'team.t': palette.team.t,
    'text.disabled': palette.text.disabled,
  };

  return rounds.map((r) => {
    const left = x(r.start);
    const w = Math.max(1.5, x(r.end) - left - 1);

    return (
      <g key={r.number} style={{ fill: fills[winnerColor(r.winner)] }}>
        <rect x={left} y={0} width={w} height={BAND_Y} opacity={0.08} />
        <rect x={left} y={BAND_Y} width={w} height={BAND_H} />
        <title>
          {`Round ${r.number}${r.winner ? `, ${r.winner} won` : ''}, ${clock(r.start)}`}
        </title>
      </g>
    );
  });
});

const Kills = memo(function Kills({
  kills,
  width,
  duration,
}: {
  kills: KillDTO[];
  width: number;
  duration: number;
}) {
  return kills.map((k, i) => {
    const x = (k.time / duration) * width;
    const Mark = k.headshot ? SvgHeadshot : SvgKill;

    return (
      <g key={i}>
        <Mark x={x} y={KILL_Y} />
        <title>
          {`${clockFine(k.time)}, ${k.victim || 'unknown'}, ${weaponName(k.weapon)}` +
            (k.headshot ? ', headshot' : '')}
        </title>
      </g>
    );
  });
});

function describe(node: Placed, kills: KillDTO[]): string {
  const h = node.highlight;

  if (!h) {
    return `Clip ${node.n}: ${node.clip?.label}, ${clock(node.start)}, ${length(node.end - node.start)}`;
  }

  const prefix = node.n > 0 ? `Clip ${node.n}: ` : '';
  const weapons = [...new Set(killsIn(kills, h.start, h.end).map((k) => weaponName(k.weapon)))];

  return [
    `${prefix}${h.title}`,
    `round ${h.round}`,
    clock(h.start),
    length(h.end - h.start),
    ...weapons,
    `score ${Math.round(h.score)}`,
  ].join(', ');
}

function open(node: Placed) {
  if (node.highlight) {
    selectHighlight(node.highlight.id);
  } else {
    selectClip(node.id);
  }

  requestSeek(node.start);
}

function Control({ node, selected, tip }: { node: Placed; selected: boolean; tip: string }) {
  const { palette } = useTheme().vars;
  const { cx, cy, r, n, highlight } = node;

  return (
    <Tooltip title={tip} disableInteractive>
      <g
        role="button"
        tabIndex={0}
        aria-label={tip}
        aria-pressed={selected}
        data-node={node.id}
        onPointerDown={(e) => e.stopPropagation()}
        onClick={() => open(node)}
        onDoubleClick={(e) => highlight && toggleHighlight(highlight, e.timeStamp)}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && highlight) {
            e.preventDefault();
            toggleHighlight(highlight, e.timeStamp);
          } else if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            open(node);
          }
        }}
      >
        {selected && (
          <circle
            cx={cx}
            cy={cy}
            r={r + 2.5}
            fill="none"
            strokeWidth={2}
            style={{ stroke: palette.text.primary }}
          />
        )}

        {n > 0 ? <SvgDisc x={cx} y={cy} r={r} n={n} /> : <SvgRing x={cx} y={cy} r={r - 1} />}
      </g>
    </Tooltip>
  );
}

type CourseProps = {
  match: MatchResult;
  clips: Clip[];
  selectedId: string | null;
  width: number;
  duration: number;
};

/** The match as a course: rounds, kills, highlights as rings and the video as gold controls. */
export const Course = memo(function Course(props: CourseProps) {
  const { match, clips, selectedId, width, duration } = props;
  const { palette } = useTheme().vars;

  const nodes = useMemo(
    () => placeNodes(courseNodes(match.highlights ?? [], clips), width, duration),
    [match.highlights, clips, width, duration],
  );
  const legs = clips.flatMap((c) => nodes.find((n) => n.clip?.id === c.id) ?? []);
  const kills = match.kills ?? [];

  return (
    <svg width={width} height={COURSE_HEIGHT} style={{ display: 'block' }}>
      <Rounds rounds={match.rounds ?? []} width={width} duration={duration} />
      <Kills kills={kills} width={width} duration={duration} />

      {nodes.map((n) => (
        <line
          key={n.id}
          x1={n.cx}
          y1={n.cy}
          x2={n.mid}
          y2={BAND_Y}
          style={{ stroke: n.n > 0 ? palette.video.main : palette.text.disabled }}
        />
      ))}

      <g
        strokeWidth={2}
        strokeLinecap="round"
        pointerEvents="none"
        style={{ stroke: palette.video.main }}
      >
        {legs.slice(1).map((b, i) => (
          <line key={b.id} x1={legs[i].cx} y1={legs[i].cy} x2={b.cx} y2={b.cy} />
        ))}
      </g>

      {/* Halos of ground colour over the legs, under every disc: a leg passes beneath. */}
      <g pointerEvents="none" style={{ fill: palette.well.main }}>
        {nodes.map((n) => (
          <circle key={n.id} cx={n.cx} cy={n.cy} r={n.r + 3} />
        ))}
      </g>

      {nodes.map((n) => (
        <Control key={n.id} node={n} selected={n.id === selectedId} tip={describe(n, kills)} />
      ))}
    </svg>
  );
});
