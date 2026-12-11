// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ButtonHTMLAttributes, ReactNode } from "react";

type Variant = "primary" | "secondary" | "danger" | "ghost";

const variants: Record<Variant, string> = {
	primary: "",
	secondary: "btn-secondary",
	danger: "btn-danger",
	ghost: "btn-ghost",
};

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
	variant?: Variant;
	children: ReactNode;
};

export function Button({ variant = "primary", className = "", children, ...rest }: Props) {
	return (
		<button className={`btn ${variants[variant]} ${className}`.trim()} {...rest}>
			{children}
		</button>
	);
}
