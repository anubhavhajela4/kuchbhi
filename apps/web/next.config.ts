import type { NextConfig } from "next";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const appDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(appDir, "../..");
const apiBaseUrl = process.env.NEXT_PUBLIC_API_BASE_URL ?? readRootEnv("NEXT_PUBLIC_API_BASE_URL");

if (apiBaseUrl) {
  process.env.NEXT_PUBLIC_API_BASE_URL = apiBaseUrl;
}

const nextConfig: NextConfig = {
  reactStrictMode: true,
  env: {
    NEXT_PUBLIC_API_BASE_URL: apiBaseUrl,
  },
};

export default nextConfig;

function readRootEnv(key: string): string | undefined {
  const envPath = path.join(repoRoot, ".env");
  if (!fs.existsSync(envPath)) {
    return undefined;
  }

  const line = fs
    .readFileSync(envPath, "utf8")
    .split(/\r?\n/)
    .find((entry) => entry.startsWith(`${key}=`));

  if (!line) {
    return undefined;
  }

  return line.slice(key.length + 1).trim().replace(/^["']|["']$/g, "");
}
