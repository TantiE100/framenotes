import { speakerColor } from "@/lib/speakers.model.ts";

const lanes = [
  {
    number: 1,
    blocks: [
      [0, 14],
      [18, 30],
      [38, 52],
      [58, 66],
      [82, 100],
    ],
  },
  {
    number: 2,
    blocks: [
      [14, 18],
      [30, 38],
      [52, 58],
      [70, 82],
    ],
  },
  {
    number: 3,
    blocks: [
      [66, 70],
      [76, 80],
    ],
  },
] as const;

const lines = [
  {
    time: "00:12",
    number: 1,
    name: "Lucía",
    text: "Como ven en pantalla, las ventas crecieron un 12 % respecto al trimestre anterior",
  },
  {
    time: "00:31",
    number: 2,
    name: "Martín",
    text: "Eso es buena señal. ¿Y la región norte? En el gráfico se ve por debajo de la meta.",
  },
  {
    time: "00:45",
    number: 1,
    name: "Lucía",
    text: "Es el punto débil. Quedó en el 78 % de la meta por el retraso en las entregas.",
  },
  { time: "01:02", number: 3, name: "Ana", text: "Creo que la campaña del norte salió demasiado tarde." },
  { time: "01:18", number: 1, name: "Lucía", text: "Entonces propongo mover la campaña del norte a enero." },
  {
    time: "01:34",
    number: 2,
    name: "Martín",
    text: "De acuerdo. Yo pido la tarifa nueva al transportista esta semana.",
  },
  {
    time: "01:52",
    number: 3,
    name: "Ana",
    text: "Y yo preparo el calendario con las fechas de las tiendas para el viernes.",
  },
  {
    time: "02:10",
    number: 1,
    name: "Lucía",
    text: "Perfecto. Queda anotado, y lo revisamos en el seguimiento semanal.",
  },
  {
    time: "02:27",
    number: 2,
    name: "Martín",
    text: "Antes de cerrar: falta validar la capacidad del almacén del sur.",
  },
] as const;

export function Specimen() {
  return (
    <div className="specimen" aria-hidden="true">
      <div className="specimen-lanes">
        {lanes.map((lane) => (
          <div className="specimen-lane" key={lane.number}>
            {lane.blocks.map(([start, end]) => (
              <span
                key={start}
                style={{
                  left: `${start}%`,
                  width: `${(end ?? 0) - (start ?? 0)}%`,
                  background: speakerColor(lane.number),
                }}
              />
            ))}
          </div>
        ))}
        <span className="specimen-playhead" />
      </div>
      <p className="eyebrow">Reunión · 3 hablantes · 5 min</p>
      <h2 className="specimen-title">Revisión trimestral</h2>
      <p className="specimen-summary">
        Las ventas crecieron un 12 % impulsadas por los clientes recurrentes, pero la región norte quedó en el 78 % de
        la meta. El equipo acordó mover la campaña a enero con un calendario nuevo.
      </p>
      <ol className="specimen-lines">
        {lines.map((line, index) => (
          <li key={line.time} style={{ "--index": index } as React.CSSProperties}>
            <span className="time">{line.time}</span>
            <span
              className="specimen-speaker"
              style={{ color: `color-mix(in srgb, ${speakerColor(line.number)} 78%, black)` }}
            >
              {line.name}
            </span>
            <span className="specimen-text">
              {index === 2 ? (
                <>
                  Es el punto débil. Quedó en el <mark className="specimen-now">78 % de la meta</mark> por el retraso en
                  las entregas.
                </>
              ) : (
                line.text
              )}
            </span>
          </li>
        ))}
      </ol>
    </div>
  );
}
