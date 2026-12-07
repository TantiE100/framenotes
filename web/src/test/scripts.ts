export type Line = { speaker: number; text: string };

export const quarterlyReview: Line[] = [
  {
    speaker: 1,
    text: "Hola a todos, soy Lucía, de ventas. Empecemos con los resultados del trimestre, que ya tienen en la pantalla.",
  },
  {
    speaker: 2,
    text: "Buenos días. Antes de entrar en cifras, ¿alguien puede confirmar que el reporte incluye las devoluciones de octubre?",
  },
  {
    speaker: 1,
    text: "Sí, quedaron incluidas. Como ven en pantalla, las ventas crecieron un 12 % respecto al trimestre anterior y el margen se mantuvo estable.",
  },
  {
    speaker: 1,
    text: "El crecimiento viene sobre todo de los clientes recurrentes: casi dos tercios de lo vendido salió de cuentas que ya teníamos.",
  },
  { speaker: 2, text: "Eso es buena señal. ¿Y la región norte? En el gráfico se ve por debajo de la meta." },
  {
    speaker: 1,
    text: "Es el punto débil. La región norte quedó en el 78 % de la meta, principalmente por el retraso en las entregas de noviembre.",
  },
  {
    speaker: 3,
    text: "Perdón que me sume tarde, soy Ana, de marketing. Si me permiten, creo que la campaña del norte salió demasiado tarde.",
  },
  {
    speaker: 2,
    text: "Coincido, Ana. La campaña debía arrancar en octubre y arrancó en la tercera semana de noviembre.",
  },
  { speaker: 1, text: "Entonces propongo mover la campaña del norte a enero, cuando el inventario ya esté repuesto." },
  {
    speaker: 2,
    text: "De acuerdo. Si la movemos a enero, necesitamos un calendario nuevo con fechas de entrega confirmadas.",
  },
  { speaker: 3, text: "Yo puedo preparar el nuevo calendario de la campaña. Lo tendría para el viernes." },
  {
    speaker: 1,
    text: "Perfecto, queda acordado: la campaña del norte pasa a enero y Ana prepara el calendario para el viernes.",
  },
  {
    speaker: 1,
    text: "Pasemos a los costos logísticos. En la siguiente diapositiva ven que el costo por envío subió un 8 %.",
  },
  {
    speaker: 2,
    text: "Esa alza se explica por el cambio de transportista. Estamos renegociando la tarifa con el proveedor actual.",
  },
  { speaker: 1, text: "¿Para cuándo tendríamos una respuesta del proveedor?" },
  {
    speaker: 2,
    text: "Les escribí esta mañana. Si responde esta semana, puedo traer las nuevas tarifas a la próxima reunión.",
  },
  {
    speaker: 1,
    text: "Bien. Martín, entonces tú das seguimiento a la tarifa del transportista y la traes la semana próxima.",
  },
  {
    speaker: 1,
    text: "Último tema: el presupuesto del próximo año. La propuesta es mantener el gasto de marketing y subir el inventario un 15 %.",
  },
  {
    speaker: 3,
    text: "Para marketing me parece razonable, siempre que podamos reasignar si el norte reacciona antes de lo previsto.",
  },
  { speaker: 2, text: "En inventario el 15 % cubre la demanda esperada, pero el almacén del sur ya está casi lleno." },
  {
    speaker: 1,
    text: "Entonces revisemos la capacidad del almacén antes de cerrar la cifra. Yo me encargo de pedir ese dato.",
  },
  { speaker: 2, text: "Perfecto. Con eso tenemos lo que necesitamos para la reunión de presupuesto." },
  { speaker: 1, text: "Gracias a todos. Cierro la reunión; en la pantalla queda el resumen de pendientes." },
];

export const weeklyFollowUp: Line[] = [
  { speaker: 1, text: "Buenas, retomamos lo de la semana pasada. Ana, ¿cómo va el calendario de la campaña?" },
  { speaker: 2, text: "Yo ya tengo novedades. La tarifa del transportista quedó cerrada con un descuento del 5 %." },
  { speaker: 3, text: "El calendario de la campaña ya está casi listo, me faltan las fechas de dos tiendas." },
  { speaker: 1, text: "Muy bien. Y del almacén del sur, ¿llegó el dato de capacidad?" },
  { speaker: 2, text: "Todavía no tenemos el dato del almacén, el encargado está de viaje hasta el jueves." },
  { speaker: 1, text: "Entonces seguimos bloqueados con eso. Lo retomamos en cuanto llegue." },
  { speaker: 3, text: "Mientras tanto avanzo con los textos de la campaña para que no se frene." },
  { speaker: 1, text: "Gracias a los dos. Nos vemos la semana próxima." },
];

export const supplierInterview: Line[] = [
  { speaker: 1, text: "Gracias por recibirnos. Queremos entender cómo calculan las tarifas por volumen." },
  {
    speaker: 2,
    text: "Claro. Trabajamos con tres tramos: hasta cien envíos, hasta quinientos y más de quinientos al mes.",
  },
  { speaker: 1, text: "¿Y el tramo se renegocia cada año o se ajusta según el movimiento real?" },
  { speaker: 2, text: "Se revisa cada seis meses. Si el volumen sube, el descuento se aplica desde el mes siguiente." },
  { speaker: 1, text: "Perfecto. Les mandamos una propuesta por escrito con los volúmenes que proyectamos." },
  { speaker: 2, text: "Nos viene bien. Con eso preparamos las condiciones antes de fin de mes." },
];

export const prototypeDemo: Line[] = [
  {
    speaker: 1,
    text: "Les muestro el prototipo en el celular. Aquí se ve la pantalla de inicio con las reuniones recientes.",
  },
  { speaker: 2, text: "Se ve limpio. ¿El botón de grabar siempre está a la mano?" },
  { speaker: 1, text: "Sí, queda fijo abajo. Al tocarlo pide permiso para el micrófono y empieza a grabar." },
  { speaker: 2, text: "¿Y qué pasa si se corta la conexión a la mitad de una grabación?" },
  { speaker: 1, text: "La grabación se guarda en el teléfono y se sube sola cuando vuelve la red." },
];

export const onboardingWorkshop: Line[] = [
  {
    speaker: 1,
    text: "Bienvenidos al taller. Hoy vamos a recorrer las primeras dos semanas de una persona nueva en el equipo.",
  },
  {
    speaker: 2,
    text: "Empecemos por la primera semana: accesos, herramientas y una reunión con cada responsable de área.",
  },
  { speaker: 1, text: "La segunda semana ya incluye una tarea real, acompañada, con revisión al final del viernes." },
  {
    speaker: 2,
    text: "Lo importante es que nadie tenga que preguntar dónde está cada cosa. Todo vive en una sola guía.",
  },
  { speaker: 1, text: "Quedamos en revisar la guía con las dudas de esta ronda y publicarla la próxima semana." },
];

export const retrospective: Line[] = [
  { speaker: 1, text: "Cerramos octubre. ¿Qué salió bien y qué queremos cambiar?" },
  { speaker: 2, text: "Salió bien el ritmo de entregas. Cambiaría la forma en que estimamos las tareas grandes." },
  { speaker: 1, text: "Anotado. Probemos estimar por tamaño en lugar de por horas durante el próximo mes." },
  { speaker: 2, text: "Me parece bien. Lo revisamos en la retrospectiva de noviembre." },
];

export const sprintClose: Line[] = [
  { speaker: 1, text: "Cerramos el sprint. Se terminaron nueve de las once historias comprometidas." },
  { speaker: 2, text: "Las dos que faltan dependen de la integración con pagos, que sigue en revisión." },
  { speaker: 1, text: "Las movemos al siguiente sprint con prioridad alta." },
];
