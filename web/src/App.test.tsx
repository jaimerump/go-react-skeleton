import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { App } from "./App";
import { api } from "./api/client";

// Mock the typed API client so the test exercises the page's render/state logic
// without a real network call (and without relative-URL quirks under jsdom).
vi.mock("./api/client", () => ({ api: { GET: vi.fn() } }));
const mockGet = vi.mocked(api.GET);

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("App", () => {
  it("renders the greeting returned by the API", async () => {
    mockGet.mockResolvedValue({
      data: { message: "Hello, Ada!" },
    } as Awaited<ReturnType<typeof api.GET>>);

    render(<App />);

    expect(await screen.findByText("Hello, Ada!")).toBeInTheDocument();
    expect(mockGet).toHaveBeenCalledWith("/greeting/{name}", {
      params: { path: { name: "Ada" } },
    });
  });
});
