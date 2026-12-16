import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { createClient } from "./api/client";
import { ReviewPage } from "./review/ReviewPage";
import "./styles.css";

// Пока нет SSO, токен берётся из ?token=… (запоминается в браузере) или VITE_DEV_TOKEN.
const params = new URLSearchParams(location.search);
const runId = Number(params.get("run") ?? 1);

function readToken(): string {
  const fromUrl = params.get("token");
  try {
    if (fromUrl) localStorage.setItem("qaf.token", fromUrl);
    return fromUrl ?? localStorage.getItem("qaf.token") ?? import.meta.env.VITE_DEV_TOKEN ?? "";
  } catch {
    return fromUrl ?? import.meta.env.VITE_DEV_TOKEN ?? "";
  }
}

const api = createClient(readToken);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ReviewPage api={api} runId={runId} />
  </StrictMode>,
);
