// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const root = path.dirname(fileURLToPath(import.meta.url));
const apiTarget = process.env.VITE_API_TARGET || "http://localhost:8096";

export default defineConfig({
	plugins: [react()],
	resolve: {
		dedupe: ["react", "react-dom", "react-router", "react-router-dom"],
		alias: {
			"@kkcore/web": path.resolve(root, "../third_party/kkcore/web/src"),
		},
	},
	server: {
		port: 5173,
		proxy: {
			"/api": apiTarget,
			"/health": apiTarget,
			"/version": apiTarget,
			"/ready": apiTarget,
		},
	},
	build: { outDir: "dist", emptyOutDir: true },
});
