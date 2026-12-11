// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import type { ReactNode, SVGAttributes } from "react";

/** Canonical KK brand color stops (aligned with theme.css teal family). */
export const KK_BRAND = {
	name: "KK",
	accent: "#0d9488",
	accentHover: "#0f766e",
	accentBright: "#2dd4bf",
	accentCyan: "#0891b2",
	accentSky: "#06b6d4",
	/** Filled mark gradient (light / default). */
	gradient: { from: "#2dd4bf", to: "#0d9488" },
	/** Brighter pair for dark-on-dark marks if needed. */
	gradientBright: { from: "#5eead4", to: "#2dd4bf" },
} as const;

const MARK_STROKE = {
	fill: "none" as const,
	stroke: "currentColor",
	strokeWidth: 1.75,
	strokeLinecap: "round" as const,
	strokeLinejoin: "round" as const,
};

export type BrandMarkSvgProps = {
	className?: string;
	children: ReactNode;
	title?: string;
} & Omit<SVGAttributes<SVGSVGElement>, "viewBox" | "children" | "fill" | "stroke" | "strokeWidth">;

/** 24×24 stroke shell for product LogoMarks — keeps weight/caps on-brand. */
export function BrandMarkSvg({ className, children, title, ...rest }: BrandMarkSvgProps) {
	return (
		<svg
			className={className}
			viewBox="0 0 24 24"
			aria-hidden={title ? undefined : true}
			role={title ? "img" : undefined}
			{...MARK_STROKE}
			{...rest}
		>
			{title ? <title>{title}</title> : null}
			{children}
		</svg>
	);
}

export type BrandGradientProps = {
	/** Gradient element id (reference with url(#id)). */
	id?: string;
	/** Use brighter stops for dark tiles. */
	bright?: boolean;
};

/** SVG linearGradient defs for filled KK marks. */
export function BrandGradient({ id = "kk-brand", bright = false }: BrandGradientProps) {
	const g = bright ? KK_BRAND.gradientBright : KK_BRAND.gradient;
	return (
		<linearGradient id={id} x1="0" y1="0" x2="1" y2="1">
			<stop offset="0%" stopColor={g.from} />
			<stop offset="100%" stopColor={g.to} />
		</linearGradient>
	);
}
