import { configs } from "@probo/eslint-config";
import { defineConfig, globalIgnores } from "eslint/config";

// FTR: Workspaces that are linted by this root config. Each gets the shared rule
// sets below; everything else is ignored so a bare `eslint .` keeps the same
// scope as the previous per-workspace configs.
const appDirs = ["apps/console/**", "apps/compliance-portal/**", "apps/employee-portal/**"];
const reactDirs = [
  ...appDirs,
  "packages/ui/**",
  "packages/hotkeys/**",
  "packages/relay/**",
  "packages/routes/**",
  "packages/tasks/**",
];
const browserDirs = [
  ...reactDirs,
  "packages/collaboration/**",
  "packages/faro/**",
];
// FTR: Node-side Vite helpers shared by the apps. Not a workspace package, so they
// are not covered by the app globs above.
const viteDirs = ["apps/vite/**"];
const lintedDirs = [...browserDirs, "packages/eslint-config/**", ...viteDirs];

export default defineConfig([
  // FTR: Keep `configs.base` global so its `globalIgnores` (dist, __generated__,
  // *.d.ts, ...) stay global rather than being scoped by a wrapping `files`.
  configs.base,
  globalIgnores([
    "examples/**",
    "pkg/**",
    // FTR: Vite public/ assets are copied as-is; not part of any tsconfig project.
    "apps/*/public/**",
    "packages/coredata/**",
    "packages/cookie-banner/**",
    "packages/cookie-banner-tcf/**",
    "packages/skills/**",
    "packages/emails/**",
    "packages/eslint-relay-plugin-types/**",
    "packages/helpers/**",
    "packages/hooks/**",
    "packages/i18n/**",
    "packages/n8n-node/**",
    "packages/prosemirror/**",
    "packages/react-lazy/**",
    "packages/tsconfig/**",
  ]),
  {
    files: lintedDirs,
    extends: [configs.ts, configs.imports, configs.stylistic],
    // FTR: Linting runs from the repo root, so pin the project service root and let
    // it resolve each file to its nearest package tsconfig.json.
    languageOptions: {
      parserOptions: {
        tsconfigRootDir: import.meta.dirname,
      },
    },
  },
  {
    files: reactDirs,
    extends: [configs.react],
  },
  {
    files: appDirs,
    extends: [configs.relay],
  },
  {
    // FTR: compliance-portal and employee-portal mutate through the awaitable
    // useMutation bound in #/lib/relay/useMutation (over @probo/relay's
    // createUseMutation), never react-relay's useMutation directly. Scoped
    // to these apps: console still uses react-relay's useMutation.
    files: ["apps/compliance-portal/**", "apps/employee-portal/**"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "react-relay",
              importNames: ["useMutation"],
              message:
                "Use useMutation from #/lib/relay/useMutation, not react-relay.",
            },
            {
              name: "i18next",
              importNames: ["default"],
              message:
                "Don't import i18next's default (global singleton). Build a dedicated instance via `import { createInstance } from \"i18next\"`.",
            },
          ],
        },
      ],
    },
  },
  {
    // FTR: Zod JIT uses eval/new Function; console CSP forbids unsafe-eval. All
    // zod usage must go through #/lib/zod which sets jitless: true.
    files: ["apps/console/**"],
    ignores: ["apps/console/src/lib/zod.ts"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "zod",
              message:
                "Import from #/lib/zod (jitless config for CSP), not zod directly.",
            },
          ],
        },
      ],
    },
  },
  {
    // FTR: The v2 kit styles with tailwind-variants/lite (no tailwind-merge): the
    // numbered scales (text-1…9, rounded-1…6, shadow-1…6) collide with the
    // color/utility namespaces and tailwind-merge would drop the scale class.
    files: ["packages/ui/src/v2/**"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "tailwind-variants",
              message:
                "Import from tailwind-variants/lite (no tailwind-merge) in v2.",
            },
            {
              name: "tailwind-merge",
              message: "The v2 kit does not use tailwind-merge.",
            },
            {
              name: "clsx",
              message: "The v2 kit does not use clsx; style via tailwind-variants/lite.",
            },
          ],
        },
      ],
    },
  },
  {
    files: browserDirs,
    ignores: ["packages/ui/tailwind.config.js"],
    extends: [configs.languageOptions.browser],
  },
  {
    files: ["packages/eslint-config/**", ...viteDirs],
    extends: [configs.languageOptions.node],
  },
  {
    // FTR: CommonJS Node. configs.base still lints these files.
    files: [
      "packages/ui/tailwind.config.js",
      ".github/actions/**/*.js",
    ],
    extends: [configs.languageOptions.node],
    languageOptions: {
      sourceType: "commonjs",
    },
  },
]);
