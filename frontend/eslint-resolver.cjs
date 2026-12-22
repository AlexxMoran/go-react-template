// Lets eslint-plugin-boundaries follow the path aliases of vite.config.ts.
const { existsSync, statSync } = require("node:fs");
const { dirname, join, resolve } = require("node:path");

const LAYERS = ["app", "pages", "features", "entities", "shared"];

exports.interfaceVersion = 2;

exports.resolve = (source, file) => {
  const layer = LAYERS.find((name) => source === `@${name}` || source.startsWith(`@${name}/`));
  if (!layer && !source.startsWith(".")) {
    return { found: false };
  }
  const target = layer ? join(__dirname, "src", source.slice(1)) : resolve(dirname(file), source);
  const candidates = [target, `${target}.ts`, `${target}.tsx`, join(target, "index.ts"), join(target, "index.tsx")];
  const path = candidates.find((candidate) => existsSync(candidate) && statSync(candidate).isFile());
  return path ? { found: true, path } : { found: false };
};
