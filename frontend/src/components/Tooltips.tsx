import { useEffect, useLayoutEffect, useRef, useState } from 'react';

const SHOW_DELAY_MS = 350;
const MARGIN_PX = 8;
const GAP_PX = 10;

type Tip = { text: string; x: number; top: number; bottom: number };

// One tooltip for the whole app, driven by data-tip attributes. The native title tooltip is
// drawn by the webview and can run off the edge of the window; this one is placed from the
// pointer and clamped inside the viewport.
export function Tooltips() {
  const [tip, setTip] = useState<Tip | null>(null);
  const [left, setLeft] = useState(0);
  const [flip, setFlip] = useState(false);
  const boxRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    let current: Element | null = null;
    const hide = () => {
      clearTimeout(timer);
      current = null;
      setTip(null);
    };

    const show = (el: Element, x: number) => {
      const text = el.getAttribute('data-tip');
      if (!text) {
        return;
      }

      const r = el.getBoundingClientRect();
      const anchor = x >= r.left && x <= r.right ? x : r.left + r.width / 2;
      timer = setTimeout(
        () => setTip({ text, x: anchor, top: r.top, bottom: r.bottom }),
        SHOW_DELAY_MS,
      );
    };

    const onOver = (e: PointerEvent) => {
      const el = e.target instanceof Element ? e.target.closest('[data-tip]') : null;
      if (el === current) {
        return;
      }

      hide();

      if (el) {
        current = el;
        show(el, e.clientX);
      }
    };

    const onFocus = (e: FocusEvent) => {
      const el = e.target instanceof Element ? e.target.closest('[data-tip]') : null;
      hide();

      if (el) {
        current = el;
        const r = el.getBoundingClientRect();
        show(el, r.left + r.width / 2);
      }
    };

    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && hide();
    document.addEventListener('pointerover', onOver);
    document.addEventListener('pointerdown', hide, true);
    document.addEventListener('focusin', onFocus);
    document.addEventListener('focusout', hide);
    document.addEventListener('keydown', onKey);
    window.addEventListener('scroll', hide, true);
    window.addEventListener('blur', hide);

    return () => {
      clearTimeout(timer);
      document.removeEventListener('pointerover', onOver);
      document.removeEventListener('pointerdown', hide, true);
      document.removeEventListener('focusin', onFocus);
      document.removeEventListener('focusout', hide);
      document.removeEventListener('keydown', onKey);
      window.removeEventListener('scroll', hide, true);
      window.removeEventListener('blur', hide);
    };
  }, []);

  useLayoutEffect(() => {
    const box = boxRef.current;
    if (!tip || !box) {
      return;
    }

    const { width, height } = box.getBoundingClientRect();
    const maxLeft = Math.max(MARGIN_PX, window.innerWidth - width - MARGIN_PX);
    setLeft(Math.min(Math.max(MARGIN_PX, tip.x - width / 2), maxLeft));
    setFlip(tip.bottom + GAP_PX + height > window.innerHeight - MARGIN_PX && tip.top > height);
  }, [tip]);

  if (!tip) {
    return null;
  }

  const style: React.CSSProperties = {
    left,
    ...(flip ? { bottom: window.innerHeight - tip.top + GAP_PX } : { top: tip.bottom + GAP_PX }),
  };

  return (
    <div ref={boxRef} className="tooltip" role="tooltip" style={style}>
      {tip.text}
    </div>
  );
}
