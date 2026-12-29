import React from 'react';
import ReactDOM from 'react-dom/client';

import CssBaseline from '@mui/material/CssBaseline';
import { StyledEngineProvider, ThemeProvider } from '@mui/material/styles';

import { App } from './App';

import { previewEngine } from './preview/engine';
import { installDebugEval, installDebugLog } from './preview/log';

import * as store from './store';
import { theme } from './theme';

import './styles.css';

void installDebugLog().then(() => installDebugEval({ store, previewEngine }));

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    {/* injectFirst lets styles.css win over the baseline while the old screens use it. */}
    <StyledEngineProvider injectFirst>
      <ThemeProvider theme={theme}>
        <CssBaseline enableColorScheme />
        <App />
      </ThemeProvider>
    </StyledEngineProvider>
  </React.StrictMode>,
);
