import { existsSync } from "node:fs";
import type { NextConfig } from "next";

// One .env for the whole repo in development. Elsewhere, settings come from the real environment.
if (process.env.NODE_ENV === "development" && existsSync("../.env")) process.loadEnvFile("../.env");

const nextConfig: NextConfig = {
  // Self-contained server bundle for the Docker image (deploy/compose.yaml).
  output: "standalone",
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
