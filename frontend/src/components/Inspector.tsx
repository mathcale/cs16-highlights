import { useEffect, useRef, useState } from 'react';

import type { MatchResult } from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Icon } from './Icon';
import { TransitionPicker } from './TransitionPicker';

import { clock, clockFine, kindLabel, length } from '../format';
import {
  moveClip,
  removeClip,
  setClipLabel,
  setClipRange,
  toggleHighlight,
  totalSeconds,
  useStore,
} from '../store';

function parseTime(text: string): number | null {
  const parts = text.trim().split(':');
  if (parts.length === 0 || parts.length > 3 || parts.some((p) => !/^\d+(\.\d*)?$/.test(p))) {
    return null;
  }

  return parts.reduce((total, p) => total * 60 + Number(p), 0);
}

function TimeField({
  label,
  value,
  onCommit,
}: {
  label: string;
  value: number;
  onCommit: (seconds: number) => void;
}) {
  const [draft, setDraft] = useState<string | null>(null);

  const commit = () => {
    const parsed = draft === null ? null : parseTime(draft);
    if (parsed !== null) {
      onCommit(parsed);
    }

    setDraft(null);
  };

  return (
    <label className="kv">
      <span>{label}</span>

      <input
        className="field mono"
        value={draft ?? clockFine(value)}
        spellCheck={false}
        onFocus={(e) => {
          setDraft(clockFine(value));
          e.currentTarget.select();
        }}
        onChange={(e) => setDraft(e.target.value)}
        onBlur={commit}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            e.currentTarget.blur();
          } else if (e.key === 'Escape') {
            e.stopPropagation();
            setDraft(null);
            e.currentTarget.blur();
          }
        }}
      />
    </label>
  );
}

export function Inspector({ match }: { match: MatchResult }) {
  const clips = useStore((s) => s.clips);
  const selectedId = useStore((s) => s.selectedClipId);
  const highlightId = useStore((s) => s.selectedHighlightId);
  const cutSelected = useStore((s) => s.cutSelected);
  const cutRef = useRef<HTMLElement>(null);
  const index = clips.findIndex((c) => c.id === selectedId);
  const clip = clips[index];
  const next = clips[index + 1];
  const highlight = (match.highlights ?? []).find((h) => h.id === highlightId);

  useEffect(() => {
    if (cutSelected) {
      cutRef.current?.scrollIntoView({ block: 'nearest' });
    }
  }, [cutSelected, selectedId]);

  let body: React.ReactNode;

  if (clip) {
    body = (
      <>
        <section className="group" aria-label="Clip">
          <h3 className="group-title">
            Clip {index + 1} of {clips.length}
          </h3>

          <label className="kv">
            <span>Name</span>

            <input
              className="field"
              value={clip.label}
              onChange={(e) => setClipLabel(clip.id, e.target.value)}
            />
          </label>

          <TimeField
            label="In"
            value={clip.start}
            onCommit={(t) => setClipRange(clip.id, { start: t }, match.durationSeconds)}
          />

          <TimeField
            label="Out"
            value={clip.end}
            onCommit={(t) => setClipRange(clip.id, { end: t }, match.durationSeconds)}
          />

          <p className="kv">
            <span>Length</span>
            <output className="value">{length(clip.end - clip.start)}</output>
          </p>

          <div className="group-actions">
            <button
              type="button"
              className="btn"
              disabled={index === 0}
              onClick={() => moveClip(clip.id, -1)}
            >
              <Icon name="left" />
              Earlier
            </button>

            <button
              type="button"
              className="btn"
              disabled={index === clips.length - 1}
              onClick={() => moveClip(clip.id, 1)}
            >
              Later
              <Icon name="right" />
            </button>

            <button type="button" className="btn" onClick={() => removeClip(clip.id)}>
              <Icon name="trash" />
              Remove
            </button>
          </div>
        </section>

        <section className="group" aria-label="Transition" data-focus={cutSelected} ref={cutRef}>
          <h3 className="group-title">{next ? `Cut to clip ${index + 2}` : 'Cut'}</h3>

          {next ? (
            <TransitionPicker clip={clip} next={next} />
          ) : (
            <p className="group-note">This is the last clip, so no transition follows it.</p>
          )}
        </section>
      </>
    );
  } else if (highlight) {
    body = (
      <section className="group" aria-label="Highlight">
        <h3 className="group-title">Highlight, not in the video</h3>

        <p className="kv">
          <span>Kind</span>
          <output className="value">{kindLabel(highlight.kind)}</output>
        </p>

        <p className="kv">
          <span>Title</span>
          <output className="value">{highlight.title}</output>
        </p>

        <p className="kv">
          <span>Round</span>
          <output className="value">{highlight.round}</output>
        </p>

        <p className="kv">
          <span>Time</span>
          <output className="value">
            {clock(highlight.start)} to {clock(highlight.end)}
          </output>
        </p>

        <p className="kv">
          <span>Kills</span>
          <output className="value">{highlight.kills}</output>
        </p>

        <div className="group-actions">
          <button type="button" className="btn" onClick={() => toggleHighlight(highlight)}>
            <Icon name="plus" />
            Add to video
          </button>
        </div>
      </section>
    );
  } else {
    const cuts = clips.filter((c, i) => i < clips.length - 1 && c.transition !== 'none').length;

    body = (
      <section className="group" aria-label="Video">
        <h3 className="group-title">Video</h3>

        <p className="kv">
          <span>Clips</span>
          <output className="value">{clips.length}</output>
        </p>

        <p className="kv">
          <span>Length</span>
          <output className="value">
            {clips.length > 0 ? clockFine(totalSeconds(clips)) : '-'}
          </output>
        </p>

        <p className="kv">
          <span>Transitions</span>
          <output className="value">{cuts}</output>
        </p>

        <p className="group-note">
          Select a clip on the timeline to trim it or to choose the transition that follows it.
        </p>
      </section>
    );
  }

  return (
    <aside className="panel inspector" aria-label="Inspector">
      <header className="panel-head">
        <h2 className="panel-title">Inspector</h2>
      </header>

      <div className="panel-scroll">{body}</div>
    </aside>
  );
}
