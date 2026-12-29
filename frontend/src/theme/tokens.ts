export const olive = {
  ground: '#3e4637',
  well: '#2b3127',
  raised: '#4c5844',
  lit: '#59654b',
  ink: '#1f2318',
  scrollThumb: '#7d8a6a',
};

export const ink = {
  primary: '#e6ead9',
  primaryLight: '#f4f6ec',
  primaryDark: '#c9d0b8',
  secondary: '#d5ddc3',
  disabled: '#99a288',
};

export const gold = '#c4b550';

export const focusRing = '#ffffff';

// VGUI edges, 1px: wells are dark top-left, buttons light top-left, a pressed button inverts.
export const sunken = 'inset 1px 1px 0 rgba(0,0,0,0.45), inset -1px -1px 0 rgba(230,234,217,0.22)';

export const raised = 'inset 1px 1px 0 rgba(230,234,217,0.28), inset -1px -1px 0 rgba(0,0,0,0.45)';

// Selection is a pale ink outline on a lighter olive. Never gold, which means "in the video".
export const picked = `inset 0 0 0 1px ${ink.primary}`;

export const fontFamily = "'Open Sans Variable', Tahoma, Verdana, sans-serif";
