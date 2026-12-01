import { defineConfig } from "eslint/config";
import js from "@eslint/js";
import astro from "eslint-plugin-astro";
import globals from "globals";
import tseslint from "typescript-eslint";

export default defineConfig(
  // Skip build output and generated types.
  { ignores: ["dist/", ".astro/", "node_modules/"] },
  js.configs.recommended,
  tseslint.configs.strict,
  astro.configs.recommended,
  // Site code runs in the browser and at build time in Node.
  { languageOptions: { globals: { ...globals.browser, ...globals.node } } },
);
