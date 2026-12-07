import React from "react";
import ReactDOM from "react-dom/client";

import "../styles.css";
import "./playground.css";
import { Shell } from "./Shell";
import { PgProvider } from "./state";

ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
  <React.StrictMode>
    <PgProvider>
      <Shell />
    </PgProvider>
  </React.StrictMode>,
);
