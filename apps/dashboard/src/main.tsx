import React from "react";
import ReactDOM from "react-dom/client";
import "./styles/global.css";

function App() {
  return (
    <main className="min-h-screen bg-zinc-950 px-6 py-8 text-zinc-50">
      <section className="mx-auto max-w-6xl">
        <p className="text-sm font-medium uppercase tracking-wide text-sky-300">
          NexusURL
        </p>
        <h1 className="mt-3 text-4xl font-semibold">Distributed URL intelligence</h1>
        <p className="mt-4 max-w-2xl text-zinc-300">
          Links, traffic, predictions, anomalies, and organization controls in one
          operational workspace.
        </p>
      </section>
    </main>
  );
}

ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
