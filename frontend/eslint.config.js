import js from "@eslint/js";
import query from "@tanstack/eslint-plugin-query";
import boundaries from "eslint-plugin-boundaries";
import prettier from "eslint-config-prettier";
import reactHooks from "eslint-plugin-react-hooks";
import reactRefresh from "eslint-plugin-react-refresh";
import { defineConfig, globalIgnores } from "eslint/config";
import globals from "globals";
import { fileURLToPath } from "node:url";
import tseslint from "typescript-eslint";

export default defineConfig([
  globalIgnores(["dist"]),
  {
    files: ["**/*.{ts,tsx}"],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
      ...query.configs["flat/recommended"],
      prettier
    ],
    languageOptions: {
      ecmaVersion: 2020,
      globals: globals.browser
    },
    rules: {
      "react-hooks/exhaustive-deps": "error",
      // A longer or more branched function is split, or the reason is written next to it.
      complexity: ["error", 15],
      "max-lines-per-function": ["error", { max: 150, skipBlankLines: true, skipComments: true }],
      "@typescript-eslint/no-unused-vars": [
        "error",
        {
          argsIgnorePattern: "^_",
          varsIgnorePattern: "^_",
          caughtErrorsIgnorePattern: "^_"
        }
      ]
    }
  },
  {
    files: ["src/**/*.{ts,tsx}"],
    plugins: { boundaries },
    settings: {
      "import/resolver": { [fileURLToPath(new URL("./eslint-resolver.cjs", import.meta.url))]: {} },
      "boundaries/elements": [
        { type: "app", pattern: "src/app" },
        { type: "pages", pattern: "src/pages/*", capture: ["slice"] },
        { type: "features", pattern: "src/features/*", capture: ["slice"] },
        { type: "entities", pattern: "src/entities/*", capture: ["slice"] },
        { type: "shared", pattern: "src/shared" }
      ]
    },
    rules: {
      "boundaries/dependencies": [
        "error",
        {
          default: "disallow",
          message: "{{ from.element.types.[0] }} must not import this: only lower layers, through index.ts of a slice",
          policies: [
            { from: { element: { type: "app" } }, allow: { to: { element: { types: ["pages", "shared"] } } } },
            { from: { element: { type: "pages" } }, allow: { to: { element: { type: "shared" } } } },
            { from: { element: { type: "features" } }, allow: { to: { element: { type: "shared" } } } },
            { from: { element: { type: "entities" } }, allow: { to: { element: { type: "shared" } } } },
            {
              from: { element: { types: ["app", "pages"] } },
              allow: { to: { element: { types: ["features", "entities"], fileInternalPath: "index.{ts,tsx}" } } }
            },
            {
              from: { element: { type: "features" } },
              allow: { to: { element: { type: "entities", fileInternalPath: "index.{ts,tsx}" } } }
            }
          ]
        }
      ]
    }
  },
  {
    files: ["src/{app,pages,features}/**/*.{ts,tsx}", "src/entities/*/{ui,model,lib}/**/*.{ts,tsx}"],
    // Connects the session and the requests when the application starts.
    ignores: ["src/app/create-session.ts"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          paths: [
            { name: "@shared/api/http-client", message: "Requests live in the api folder of an entity." },
            { name: "@shared/api/event-stream", message: "Streams live in the api folder of an entity." },
            { name: "axios", message: "Use the functions of an entity." }
          ]
        }
      ]
    }
  }
]);
