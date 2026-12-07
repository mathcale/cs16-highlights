import React from 'react';
import ReactDOM from 'react-dom/client';

import { App } from './App';

import { previewEngine } from './preview/engine';
import { installDebugEval, installDebugLog } from './preview/log';

import * as store from './store';

import './styles.css';

void installDebugLog().then(() => installDebugEval({ store, previewEngine }));

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
