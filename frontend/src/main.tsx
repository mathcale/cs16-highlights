import React from 'react';
import ReactDOM from 'react-dom/client';

import CssBaseline from '@mui/material/CssBaseline';
import { ThemeProvider } from '@mui/material/styles';

import { App } from './App';

import { installDebugEval, installDebugLog } from './preview/log';

import * as store from './store';
import { theme } from './theme';

void installDebugLog().then(async () => {
  const { previewEngine } = await import('./preview/engine');

  await installDebugEval({ store, previewEngine });
});

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <ThemeProvider theme={theme}>
      <CssBaseline enableColorScheme />
      <App />
    </ThemeProvider>
  </React.StrictMode>,
);
