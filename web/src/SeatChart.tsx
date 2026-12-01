import type { SeatResult } from './api';

const listColors: Record<string, string> = {
  smer: '#bd3238',
  ps: '#733f96',
  hlas: '#b84170',
  olano: '#397743',
  kdh: '#2184a4',
  sas: '#71831e',
  sns: '#244c91',
  republika: '#5e5e55',
  aliancia: '#bd741f',
  dem: '#258479',
};

// Keep each row even so the center line falls between the 75th and 76th seats.
const seatPositions = [20, 24, 30, 36, 40].flatMap((count, row) =>
  Array.from({ length: count }, (_, seat) => {
    const angle = Math.PI * (seat + .5) / count;
    const radius = 62 + 15 * row;
    return {
      angle,
      left: ((128 - radius * Math.cos(angle)) / 256) * 100 + '%',
      top: ((128 - radius * Math.sin(angle)) / 134) * 100 + '%',
    };
  }),
).sort((a, b) => a.angle - b.angle);

export function SeatChart({ title, seats, result }: {
  title: string;
  seats: SeatResult[];
  result: 'official' | 'simulated';
}) {
  const groups = seats.map(seat => ({
    id: seat.id,
    name: seat.id === 'olano' ? 'OĽANO a priatelia' : seat.name,
    count: seat[result] ?? 0,
    color: listColors[seat.id] ?? '#605e54',
  })).filter(group => group.count > 0)
    .sort((a, b) => b.count - a.count);
  const colors = groups.flatMap(group => Array<string>(group.count).fill(group.color));

  return <figure className="card seat-chart">
    <figcaption>{title}</figcaption>
    <div className="seat-chart-arc" aria-hidden="true">
      {seatPositions.map(({ left, top }, index) =>
        <span className="seat-dot" key={index} style={{ left, top, backgroundColor: colors[index] }} />,
      )}
      <span className="seat-majority-line" />
    </div>
    <p className="seat-majority"><strong>76</strong> kresiel na väčšinu</p>
    <ul className="seat-legend">
      {groups.map(group => <li key={group.id}>
        <span className="seat-swatch" style={{ backgroundColor: group.color }} aria-hidden="true" />
        <span>{group.name}</span>
        <strong>{group.count}</strong>
      </li>)}
    </ul>
  </figure>;
}
