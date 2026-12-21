import createClient from "openapi-fetch";
import type { paths } from "./schema";

// Typed client over the generated OpenAPI paths (ADR 0004). The browser always
// calls a relative `/api`: in dev the Vite proxy strips the prefix and forwards
// to the api container (see vite.config.ts), so the frontend stays host-agnostic
// and CORS-free. No hand-written request/response types.
export const api = createClient<paths>({ baseUrl: "/api" });
