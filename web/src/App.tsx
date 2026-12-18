// Minimal placeholder page. The frontend ships no real features in the
// skeleton (that is the Frontend issue); this exists so the web service boots
// and hot reload can be verified. The Vite dev proxy forwards relative `/api`
// calls to the api container (see vite.config.ts).
export function App() {
  return (
    <main>
      <h1>go-react-skeleton</h1>
      <p>The local-dev stack is running.</p>
    </main>
  );
}
