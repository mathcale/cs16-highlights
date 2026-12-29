import { requestSeek, setCursor, setScrubbing } from '../../store';

/** Follows the pointer that pressed the element until it is released. */
export function followPointer(
  e: React.PointerEvent<Element>,
  move: (ev: PointerEvent) => void,
  end?: () => void,
) {
  const target = e.currentTarget as HTMLElement;
  target.setPointerCapture(e.pointerId);

  const up = () => {
    target.removeEventListener('pointermove', move);
    target.removeEventListener('pointerup', up);
    target.removeEventListener('pointercancel', up);
    end?.();
  };

  target.addEventListener('pointermove', move);
  target.addEventListener('pointerup', up);
  target.addEventListener('pointercancel', up);
}

/** The time under the pointer on an element that spans `from` to `to`, in tenths of a second. */
export function timeUnder(element: Element, clientX: number, from: number, to: number): number {
  const box = element.getBoundingClientRect();
  const t = from + ((clientX - box.left) / box.width) * (to - from);

  return Math.round(Math.min(to, Math.max(from, t)) * 10) / 10;
}

/** Drags the playhead along a time axis and seeks the preview where it is let go. */
export function scrub(e: React.PointerEvent<Element>, from: number, to: number) {
  if (e.button !== 0) {
    return;
  }

  const element = e.currentTarget;
  let last = timeUnder(element, e.clientX, from, to);
  setScrubbing(true);
  setCursor(last);

  followPointer(
    e,
    (ev) => {
      last = timeUnder(element, ev.clientX, from, to);
      setCursor(last);
    },
    () => {
      setScrubbing(false);
      requestSeek(last);
    },
  );
}
