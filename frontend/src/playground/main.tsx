import React from 'react';
import ReactDOM from 'react-dom/client';

import { Shell } from './Shell';

import { PgProvider } from './state';

import '../styles.css';
import './playground.css';

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <PgProvider>
      <Shell />
    </PgProvider>
  </React.StrictMode>,
);
