import { useEffect, useState } from "react";
import { api } from "./api/client";

// Example page: calls the example API route (GET /greeting/{name}) through the
// typed client and renders the result. This is the frontend pattern for feature
// work — fetch via the generated client, handle loading/error/data states.
type Result = { name: string; message?: string; error?: string };

export function App() {
  const [name, setName] = useState("Ada");
  const [result, setResult] = useState<Result>();

  useEffect(() => {
    let cancelled = false;

    api
      .GET("/greeting/{name}", { params: { path: { name } } })
      .then(({ data, error }) => {
        if (cancelled) return;
        setResult(
          error
            ? { name, error: error.detail ?? "Request failed" }
            : { name, message: data.message },
        );
      });

    return () => {
      cancelled = true;
    };
  }, [name]);

  // Only trust a result that matches the name currently in the input;
  // otherwise we are still loading the greeting for the latest name.
  const fresh = result?.name === name ? result : undefined;

  return (
    <main>
      <h1>go-react-skeleton</h1>
      <label>
        Name: <input value={name} onChange={(e) => setName(e.target.value)} />
      </label>
      {fresh?.error ? (
        <p role="alert">Error: {fresh.error}</p>
      ) : (
        <p>{fresh?.message ?? "Loading…"}</p>
      )}
    </main>
  );
}
