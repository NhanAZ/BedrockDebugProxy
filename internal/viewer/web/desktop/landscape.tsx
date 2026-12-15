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
      </g>,
    );
  };
  const grass = ["#88dd9c", "#3e9f7d", "#226360"],
    pine = ["#51bf8a", "#16836d", "#105954"],
    stone = ["#47606d", "#32465a", "#1e3045"],
    bark = ["#ae8767", "#805c4d", "#523e3e"];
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
        cube(x, y, 7, 18, [(i + j) % 2 ? "#5cc4ca" : "#55afc1", "#2c95af", "#256b8d"]);
        continue;
      }
      cube(x, y - height, 7, 18, (i + j) % 3 ? grass : ["#70cd88", "#3b9273", "#276f62"]);
      if (["2-4", "4-2", "4-6", "10-5", "10-3", "4-8"].includes(i + "-" + j)) {
        cube(x, y - height - 20, 20, 4, bark);
        for (let k = 0; k < 4; k++) cube(x, y - height - 28 - k * 11, 11, 20 - k * 4, pine);
      } else if ((i * 5 + j) % 7 === 0) cube(x, y - height - 7, 7, 5, ["#c3d99a", "#7eaf70", "#4a8f66"]);
    }
  return (
    <svg className="terrain" aria-hidden viewBox="0 -39 480 270" fill="none">
      <g opacity=".32" stroke="#5c9585" strokeWidth=".75">
        {Array.from({ length: 23 }, (_, i) => (
          <path key={i} d={`M${i * 36 - 480} 0l510 255M${i * 36 + 90} 0L${i * 36 - 420} 255`} />
        ))}
      </g>
      {blocks}
    </svg>
  );
});
