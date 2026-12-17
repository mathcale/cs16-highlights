export function clock(seconds: number): string {
  const total = Math.max(0, Math.round(seconds));

  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const ss = String(s).padStart(2, '0');

  if (h > 0) {
    return `${h}:${String(m).padStart(2, '0')}:${ss}`;
  }

  return `${m}:${ss}`;
}

export function length(seconds: number): string {
  return `${seconds.toFixed(1)}s`;
}

export function size(bytes: number): string {
  const mib = 1 << 20;
  const nbsp = '\u00a0';

  if (bytes < mib) {
    return `${Math.round(bytes / 1024)}${nbsp}KiB`;
  }

  if (bytes < 1024 * mib) {
    return `${(bytes / mib).toFixed(1)}${nbsp}MiB`;
  }

  return `${(bytes / (1024 * mib)).toFixed(2)}${nbsp}GiB`;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
});

const dateYearFormat = new Intl.DateTimeFormat(undefined, {
  day: 'numeric',
  month: 'short',
  year: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
});

export function date(unixSeconds: number): string {
  const d = new Date(unixSeconds * 1000);
  const fmt = d.getFullYear() === new Date().getFullYear() ? dateFormat : dateYearFormat;

  return fmt.format(d);
}

const KIND_LABELS: Record<string, string> = {
  ace: 'ACE',
  penta_kill: '5K',
  quad_kill: '4K',
  triple_kill: '3K',
  double_kill: '2K',
  clutch: 'CLUTCH',
  headshot_streak: 'HS',
  knife_kill: 'KNIFE',
  grenade_kill: 'NADE',
  awp_multi: 'AWP',
  opening_kill: 'OPEN',
  round_winning_kill: 'WIN',
};

const KIND_TIERS: Record<string, string> = {
  ace: 'top',
  penta_kill: 'top',
  quad_kill: 'top',
  clutch: 'cool',
  triple_kill: 'mid',
  awp_multi: 'mid',
  headshot_streak: 'hs',
  knife_kill: 'low',
};

export function kindTier(kind: string): string {
  return KIND_TIERS[kind] ?? 'plain';
}

export function kindLabel(kind: string): string {
  return (
    KIND_LABELS[kind] ??
    kind
      .replace(/_kill$/, '')
      .slice(0, 5)
      .toUpperCase()
  );
}

export function weaponName(weapon: string): string {
  return weapon.replace(/^weapon_/, '');
}

export function clockFine(seconds: number): string {
  const tenths = Math.round(Math.max(0, seconds) * 10);
  const h = Math.floor(tenths / 36000);
  const m = Math.floor((tenths % 36000) / 600);
  const s = `${String(Math.floor((tenths % 600) / 10)).padStart(2, '0')}.${tenths % 10}`;

  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
}

export function eta(seconds: number): string {
  if (!(seconds >= 0)) {
    return '';
  }

  const total = Math.round(seconds);
  if (total < 60) {
    return `${total}s left`;
  }

  return `${Math.floor(total / 60)}m ${String(total % 60).padStart(2, '0')}s left`;
}
