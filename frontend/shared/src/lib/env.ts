import "server-only";

import { z } from "zod";

/** Server-only environment, validated once at startup. See .env.example. */
const schema = z.object({
  BACKEND_URL: z.url().default("http://localhost:8080"),
});

export const serverEnv = schema.parse({
  BACKEND_URL: process.env.BACKEND_URL,
});
