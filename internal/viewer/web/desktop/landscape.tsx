import { memo } from "react";

// A small isometric landscape built from shaded block faces. No game textures.
export const Landscape = memo(function Landscape() {
  const blocks: React.ReactNode[] = [];
  const cube = (x: number, y: number, h: number, w: number, colors: string[]) => {
    const v = w / 2;
    blocks.push(
      <g
        key={blocks.length}
        transform={"translate(" + x + "," + y + ")"}
        strokeWidth=".65"
        strokeLinejoin="round"
      >
        <path fill={colors[1]} stroke={colors[1]} d={`M${-w} 0L0 ${v}v${h}L${-w} ${h}Z`} />
        <path fill={colors[2]} stroke={colors[2]} d={`M${w} 0L0 ${v}v${h}L${w} ${h}Z`} />
        <path fill={colors[0]} stroke={colors[0]} d={`M0 ${-v}L${w} 0L0 ${v}L${-w} 0Z`} />
        {w === 18 && h === 7 && <path fill="url(#rock)" d="M0 -9L18 0L0 9L-18 0Z" />}
      </g>,
    );
  };
  const grass = ["#d8d8d8", "#979797", "#616161"],
    pine = ["#f3f3f3", "#9e9e9e", "#505050"],
    stone = ["#555555", "#414141", "#292929"],
    bark = ["#919191", "#616161", "#393939"];
  for (let i = 0; i < 13; i++)
    for (let j = 0; j < 11; j++) {
      const x = 237 + (i - j) * 18,
        y = 33 + (i + j) * 9;
      const r = Math.hypot((i - 6) / 6, (j - 5) / 5);
      if (r > 1.1 || (r > 0.92 && (i + j) % 4 === 0)) continue;
      const water = Math.abs(i - 6 - Math.round(1.6 * Math.sin(j * 0.65))) <= 1;
      const height = water
        ? 0
        : 12 + Math.max(0, 4 - Math.abs(i - 3) - Math.abs(j - 3)) * 13 + (i >= 10 && j < 7 ? 14 : 0);
      cube(x, y - height + 5, 32 + height, 18, stone);
      if (water) {
        cube(x, y, 7, 18, [(i + j) % 2 ? "#666666" : "#5d5d5d", "#494949", "#333333"]);
        continue;
      }
      cube(x, y - height, 7, 18, (i + j) % 3 ? grass : ["#c2c2c2", "#858585", "#4c4c4c"]);
      if (["2-4", "4-2", "4-6", "10-5", "10-3", "4-8"].includes(i + "-" + j)) {
        cube(x, y - height - 20, 20, 4, bark);
        for (let k = 0; k < 4; k++) cube(x, y - height - 28 - k * 11, 11, 20 - k * 4, pine);
      } else if ((i * 5 + j) % 7 === 0) cube(x, y - height - 7, 7, 5, ["#ffffff", "#adadad", "#777777"]);
    }
  return (
    <svg className="terrain" aria-hidden viewBox="0 -39 480 270" fill="none">
      <defs>
        <pattern
          id="rock"
          width="36"
          height="18"
          patternUnits="userSpaceOnUse"
          patternTransform="matrix(1 .5 -1 .5 0 0)"
        >
          <path
            fill="#000"
            opacity=".17"
            d="M0 0h9v4.5H4.5V9H0zM13.5 4.5h9v9h-9zM27 9h9v4.5h-9zM4.5 13.5H9V18H4.5z"
          />
          <path
            fill="#fff"
            opacity=".23"
            d="M9 0h9v4.5H9zM22.5 9H27v9h-9v-4.5h4.5zM4.5 9H9v4.5H4.5zM31.5 0H36v4.5h-4.5z"
          />
        </pattern>
      </defs>
      {blocks}
    </svg>
  );
});
