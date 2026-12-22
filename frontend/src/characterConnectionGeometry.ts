import { CharacterConnectionSide, type CharacterCanvasPosition as Point } from '../bindings/changeme/internal/project';
import { m } from './paraglide/messages.js';

export const connectionPorts = [
  { side: CharacterConnectionSide.CharacterConnectionTop, x: 0, y: -1, label: m.character_connection_top },
  { side: CharacterConnectionSide.CharacterConnectionRight, x: 1, y: 0, label: m.character_connection_right },
  { side: CharacterConnectionSide.CharacterConnectionBottom, x: 0, y: 1, label: m.character_connection_bottom },
  { side: CharacterConnectionSide.CharacterConnectionLeft, x: -1, y: 0, label: m.character_connection_left },
];

export type ConnectionPort = typeof connectionPorts[number];

export function connectionCurve(start: Point, from: ConnectionPort, end: Point, to: ConnectionPort | undefined,
  bounds: { width: number; height: number }) {
  const bend = Math.max(26, Math.min(100, Math.hypot(end.x - start.x, end.y - start.y) * .4));
  const control = (point: Point, port: ConnectionPort) => ({
    x: Math.max(14, Math.min(point.x + port.x * bend, bounds.width - 14)),
    y: Math.max(14, Math.min(point.y + port.y * bend, bounds.height - 14)),
  });
  const first = control(start, from);
  const second = to ? control(end, to) : end;
  return {
    path: `M ${start.x} ${start.y} C ${first.x} ${first.y} ${second.x} ${second.y} ${end.x} ${end.y}`,
    midpoint: {
      x: (start.x + 3 * first.x + 3 * second.x + end.x) / 8,
      y: (start.y + 3 * first.y + 3 * second.y + end.y) / 8,
    },
  };
}
