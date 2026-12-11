// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

/** Sparse pinpricks. Each row is [x%, y%, delay class 1–4, bright]. */
const sparks = [
	[8, 12, 1, 1],
	[16, 38, 2, 0],
	[24, 62, 3, 0],
	[33, 18, 4, 1],
	[41, 48, 1, 0],
	[49, 24, 2, 1],
	[56, 68, 3, 0],
	[63, 32, 4, 0],
	[71, 14, 1, 1],
	[77, 52, 2, 0],
	[85, 28, 3, 1],
	[91, 64, 4, 0],
	[13, 76, 2, 0],
	[37, 82, 4, 0],
	[68, 78, 1, 0],
	[94, 42, 3, 1],
] as const;

/** Logarithmic spiral in a 400×400 box. Two arms, half a turn apart. */
function spiral(phase: number) {
	const parts: string[] = [];
	const steps = 96;
	const wind = Math.PI * 2.15;
	for (let i = 0; i <= steps; i++) {
		const f = i / steps;
		const t = phase + f * wind;
		const radius = 16 * Math.exp(0.3 * f * wind);
		const x = 200 + Math.cos(t) * radius;
		const y = 200 + Math.sin(t) * radius;
		parts.push(`${i === 0 ? "M" : "L"}${x.toFixed(1)} ${y.toFixed(1)}`);
	}
	return parts.join(" ");
}

const armA = spiral(0.5);
const armB = spiral(0.5 + Math.PI);

function knots(phase: number) {
	return [0.22, 0.4, 0.58, 0.76, 0.9].map((f, i) => {
		const t = phase + f * Math.PI * 2.15;
		const radius = 16 * Math.exp(0.3 * f * Math.PI * 2.15);
		return {
			cx: Number((200 + Math.cos(t) * radius).toFixed(1)),
			cy: Number((200 + Math.sin(t) * radius).toFixed(1)),
			r: 6 + (i % 3) * 2.5,
		};
	});
}

const galaxyKnots = [...knots(0.5), ...knots(0.5 + Math.PI)];

/** Shared login/app ambient: tilted spiral galaxy, nebulae, dense stars, meteors. */
export function AnimatedBackground({ className = "" }: { className?: string }) {
	return (
		<div className={`ambient-bg ${className}`.trim()} aria-hidden>
			<div className="ambient-void" />
			<div className="ambient-nebula ambient-nebula-a" />
			<div className="ambient-nebula ambient-nebula-b" />
			<div className="ambient-nebula ambient-nebula-c" />
			<div className="ambient-nebula ambient-nebula-d" />
			<div className="ambient-galaxy">
				<div className="ambient-galaxy-flat">
					<div className="ambient-galaxy-halo" />
					<svg className="ambient-galaxy-arms" viewBox="0 0 400 400">
						<path className="ambient-galaxy-arm ambient-galaxy-arm-wide" d={armA} />
						<path
							className="ambient-galaxy-arm ambient-galaxy-arm-wide ambient-galaxy-arm-b"
							d={armB}
						/>
						<path className="ambient-galaxy-arm" d={armA} />
						<path className="ambient-galaxy-arm ambient-galaxy-arm-b" d={armB} />
						{galaxyKnots.map((knot) => (
							<circle
								key={`${knot.cx}-${knot.cy}`}
								className="ambient-galaxy-knot"
								cx={knot.cx}
								cy={knot.cy}
								r={knot.r}
							/>
						))}
					</svg>
					<div className="ambient-galaxy-bar" />
					<div className="ambient-galaxy-lane" />
				</div>
				<div className="ambient-galaxy-bulge" />
				<div className="ambient-galaxy-core" />
			</div>
			<div className="ambient-stars ambient-stars-far" />
			<div className="ambient-stars ambient-stars-mid" />
			<div className="ambient-stars ambient-stars-near" />
			<div className="ambient-stars ambient-stars-core" />
			<div className="ambient-sparks">
				{sparks.map(([x, y, delay, bright], i) => (
					<span
						key={i}
						className={`ambient-spark ambient-spark-d${delay}${bright ? " ambient-spark-bright" : ""}`}
						style={{ left: `${x}%`, top: `${y}%` }}
					/>
				))}
			</div>
			<svg
				className="ambient-cosmos"
				viewBox="0 0 1200 800"
				preserveAspectRatio="xMidYMid slice"
				xmlns="http://www.w3.org/2000/svg"
			>
				<g className="ambient-constellation" fill="none">
					<path
						className="ambient-star-link"
						d="M160 200 L300 280 L480 220 L640 300 L820 240 L980 310"
					/>
					<path
						className="ambient-star-link ambient-star-link-b"
						d="M200 520 L360 460 L540 540 L720 470 L920 530"
					/>
				</g>
				<g className="ambient-star-nodes">
					{[
						[160, 200],
						[300, 280],
						[480, 220],
						[640, 300],
						[820, 240],
						[980, 310],
						[200, 520],
						[360, 460],
						[540, 540],
						[720, 470],
						[920, 530],
					].map(([cx, cy], i) => (
						<circle
							key={i}
							className={`ambient-star-node ambient-star-node-${(i % 4) + 1}`}
							cx={cx}
							cy={cy}
							r={i % 3 === 0 ? 2.2 : 1.4}
						/>
					))}
				</g>
			</svg>
			<div className="ambient-meteor ambient-meteor-1" />
			<div className="ambient-meteor ambient-meteor-2" />
			<div className="ambient-meteor ambient-meteor-3" />
			<div className="ambient-haze" />
		</div>
	);
}
