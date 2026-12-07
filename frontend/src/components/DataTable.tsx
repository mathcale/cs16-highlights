import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';

import { Icon } from './Icon';

export type Column<T> = {
  key: string;
  label: string;
  width?: string;
  numeric?: boolean;
  sort: (row: T) => string | number;
  cell: (row: T) => ReactNode;
};

type Props<T> = {
  label: string;
  rows: T[];
  columns: Column<T>[];
  rowKey: (row: T) => string;
  selected: string | null;
  onSelect: (key: string | null) => void;
  onOpen: (row: T) => void;
  onRemove?: (row: T) => void;
  rowState?: (row: T) => 'missing' | undefined;
  initialSort: { key: string; desc: boolean };
};

const PAGE_ROWS = 10;

export function DataTable<T>({
  label,
  rows,
  columns,
  rowKey,
  selected,
  onSelect,
  onOpen,
  onRemove,
  rowState,
  initialSort,
}: Props<T>) {
  const [sort, setSort] = useState(initialSort);
  const wrapRef = useRef<HTMLDivElement>(null);
  const moved = useRef(false);

  const sorted = useMemo(() => {
    const col = columns.find((c) => c.key === sort.key) ?? columns[0];
    const dir = sort.desc ? -1 : 1;

    return [...rows].sort((a, b) => {
      const x = col.sort(a);
      const y = col.sort(b);
      const order =
        typeof x === 'number' && typeof y === 'number'
          ? x - y
          : String(x).localeCompare(String(y), undefined, { numeric: true, sensitivity: 'base' });

      return order * dir;
    });
  }, [rows, columns, sort]);

  const index = sorted.findIndex((r) => rowKey(r) === selected);

  useEffect(() => {
    if (sorted.length > 0 && index < 0) {
      onSelect(rowKey(sorted[0]));
    }
  }, [sorted, index, onSelect, rowKey]);

  useEffect(() => {
    if (moved.current) {
      moved.current = false;
      wrapRef.current
        ?.querySelector('[aria-selected="true"]')
        ?.scrollIntoView({ block: 'nearest' });
    }
  }, [selected]);

  const go = (to: number) => {
    const next = sorted[Math.min(sorted.length - 1, Math.max(0, to))];
    if (next) {
      moved.current = true;
      onSelect(rowKey(next));
    }
  };

  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.altKey || e.ctrlKey || e.metaKey) {
      return;
    }

    const row = sorted[index];
    const steps: Record<string, number> = {
      ArrowDown: index + 1,
      ArrowUp: index - 1,
      PageDown: index + PAGE_ROWS,
      PageUp: index - PAGE_ROWS,
      Home: 0,
      End: sorted.length - 1,
    };

    if (e.key in steps) {
      e.preventDefault();
      go(steps[e.key]);
    } else if (e.key === 'Enter' && row) {
      e.preventDefault();
      onOpen(row);
    } else if (e.key === 'Delete' && row && onRemove) {
      e.preventDefault();
      onRemove(row);
    }
  };

  return (
    <div
      className="table-wrap"
      ref={wrapRef}
      tabIndex={0}
      role="group"
      aria-label={label}
      onKeyDown={onKeyDown}
    >
      <table className="table" role="grid" aria-rowcount={sorted.length}>
        <colgroup>
          {columns.map((c) => (
            <col key={c.key} style={{ width: c.width }} />
          ))}
        </colgroup>

        <thead>
          <tr>
            {columns.map((c) => {
              const active = sort.key === c.key;

              return (
                <th
                  key={c.key}
                  scope="col"
                  data-numeric={c.numeric}
                  aria-sort={active ? (sort.desc ? 'descending' : 'ascending') : 'none'}
                >
                  <button
                    type="button"
                    className="th-button"
                    tabIndex={-1}
                    onClick={() => setSort({ key: c.key, desc: active ? !sort.desc : false })}
                  >
                    <span>{c.label}</span>
                    {active && <Icon name={sort.desc ? 'down' : 'up'} />}
                  </button>
                </th>
              );
            })}
          </tr>
        </thead>

        <tbody>
          {sorted.map((row) => {
            const key = rowKey(row);

            return (
              <tr
                key={key}
                aria-selected={key === selected}
                data-state={rowState?.(row)}
                onClick={() => onSelect(key)}
                onDoubleClick={() => onOpen(row)}
              >
                {columns.map((c) => (
                  <td key={c.key} data-numeric={c.numeric}>
                    {c.cell(row)}
                  </td>
                ))}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
