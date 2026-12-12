import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { setNonce } from "get-nonce";
import "./index.css";
import { App } from "./App";

const styleNonce = document.querySelector<HTMLLinkElement>('link[rel="stylesheet"]')?.nonce;
if (styleNonce) setNonce(styleNonce);

const rootEl = document.getElementById("root");
if (rootEl) {
  createRoot(rootEl).render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}
