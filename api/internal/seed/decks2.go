package seed

import "fmt"

func defenseDeck(survey, sourceID int64) Play {
	return func(env *Env) (string, error) {
		answers := Q{DatasetID: survey, Measures: []Measure{{Aggregate: "count"}}}
		users := Q{DatasetID: survey, Filters: []Filter{{Column: "usa_la_app", Op: "eq", Values: []string{"Sí"}}}, Measures: []Measure{{Aggregate: "count"}}}
		byCareer := Q{DatasetID: survey, GroupBy: []Group{{Column: "carrera"}}, Measures: []Measure{{Column: "satisfaccion", Aggregate: "avg"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
		byChannel := Q{DatasetID: survey, GroupBy: []Group{{Column: "medio_por_el_que_la_conocio"}}, Measures: []Measure{{Aggregate: "count"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
		total, err := env.Value(answers)
		if err != nil {
			return "", err
		}
		adoption, err := env.app.Calc.Evaluate(env.ctx, env.catalog, shareOf(users, answers))
		if err != nil {
			return "", err
		}
		for _, query := range []Q{answers, users, byCareer, byChannel} {
			if err := env.Call("query_data", query); err != nil {
				return "", err
			}
		}
		if err := env.Call("calculate", el{"op": "share", "operands": []Q{users, answers}}); err != nil {
			return "", err
		}
		steps := []struct {
			tool  string
			input any
		}{
			{"set_outline", outline("Separación de residuos en el campus",
				[3]string{"Separación de residuos en el campus", "cover", "Portada de la defensa"},
				[3]string{"El problema", "title_text", "Residuos que no se separan"},
				[3]string{"Objetivos", "two_columns", "Objetivo general y específicos"},
				[3]string{"Lo que dijo la encuesta", "stat", "Adopción entre quienes respondieron"},
				[3]string{"Satisfacción por carrera", "chart", "Promedio de satisfacción"},
				[3]string{"Cómo se enteraron", "chart", "Medios de difusión"},
				[3]string{"Presupuesto", "table", "Costo por rubro"},
				[3]string{"Gracias", "closing", "Cierre"})},
			{"create_slide", slide("cover", "Preséntate y nombra al equipo antes de empezar.", nil,
				titleEl("Separación de residuos en el campus"), textEl("subtitle", "Defensa de proyecto · Ingeniería de Sistemas"))},
			{"create_slide", slide("title_text", "Apóyate en la cifra de residuos por día para abrir la defensa.", []cite{
				{SourceID: sourceID, Section: "Problema", Quote: "El campus genera cerca de 640 kilogramos de residuos por día", Claim: "El campus genera unos 640 kg de residuos por día"},
			}, titleEl("El problema"), bulletsEl("body", "", "El campus genera cerca de 640 kg de residuos por día", "Menos del 15 % se separa en origen", "Los contenedores actuales no distinguen papel, plástico y orgánicos"))},
			{"create_slide", slide("two_columns", "Lee el objetivo general y pasa a los específicos.", []cite{
				{SourceID: sourceID, Section: "Objetivo general", Quote: "Aumentar la separación de residuos en origen hasta el 40 % en un semestre", Claim: "La meta es llegar a 40 % de separación en un semestre"},
			}, titleEl("Objetivos"), bulletsEl("left", "General", "Llegar a 40 % de separación en origen en un semestre"), bulletsEl("right", "Específicos", "Instalar 24 puntos de separación", "Capacitar al personal de limpieza", "Medir cada semana los kilogramos por tipo"))},
			{"create_slide", slide("stat", "La encuesta se aplicó durante dos meses a estudiantes de cinco carreras.", nil,
				titleEl("Lo que dijo la encuesta"), statEl(percent(adoption), "Ya usan la app de seguimiento", fmt.Sprintf("%s respuestas válidas", whole(total))))},
			{"create_slide", slide("chart", "Sistemas es la carrera más satisfecha; pregunta por qué en la defensa.", nil,
				titleEl("Satisfacción por carrera"), chartEl("bar_horizontal", byCareer, "carrera", "", "puntos"), textEl("caption", "Promedio de satisfacción de 1 a 5"))},
			{"create_slide", slide("chart", "Los compañeros son un canal clave: úsalo en la campaña.", nil,
				titleEl("Cómo se enteraron"), chartEl("pie", byChannel, "medio_por_el_que_la_conocio", "", "respuestas"))},
			{"create_slide", slide("table", "El presupuesto sale del perfil del proyecto.", []cite{
				{SourceID: sourceID, Section: "Presupuesto", Quote: "El presupuesto estimado es de 18 500 Bs", Claim: "El presupuesto total estimado es de 18 500 Bs"},
			}, titleEl("Presupuesto"), manualTable([]string{"Rubro", "Costo (Bs)"}, [][]string{{"Contenedores", "11 200"}, {"Señalética", "3 100"}, {"Capacitación", "1 800"}, {"Campaña", "2 400"}}))},
			{"create_slide", slide("closing", "Agradece y abre la ronda de preguntas.", nil,
				titleEl("Gracias"), textEl("subtitle", "Preguntas del tribunal"))},
			{"suggest_next", el{"items": []string{"Agrega el cronograma de diez semanas", "Explica qué pasa con los laboratorios"}}},
		}
		for _, step := range steps {
			if err := env.Call(step.tool, step.input); err != nil {
				return "", err
			}
		}
		return "Armé la defensa con el problema, los objetivos, la encuesta y el presupuesto del perfil.", nil
	}
}

func proposalDeck() Play {
	return func(env *Env) (string, error) {
		steps := []struct {
			tool  string
			input any
		}{
			{"set_outline", outline("Propuesta de soporte técnico",
				[3]string{"Propuesta de soporte técnico", "cover", "Portada"},
				[3]string{"Lo que necesita su equipo", "title_text", "Necesidades"},
				[3]string{"Nuestra propuesta", "two_columns", "Alcance y entregables"},
				[3]string{"Planes y precios", "table", "Tres planes"},
				[3]string{"Lo que dicen otros clientes", "quote", "Testimonio"},
				[3]string{"Siguiente paso", "closing", "Cierre"})},
			{"create_slide", slide("cover", "", nil, titleEl("Propuesta de soporte técnico"), textEl("subtitle", "Para Cliente Ejemplo S.A."))},
			{"create_slide", slide("title_text", "Confirma estas necesidades con el cliente antes de presentar los planes.", nil,
				titleEl("Lo que necesita su equipo"), bulletsEl("body", "", "Atención de incidencias en horario laboral", "Mantenimiento preventivo de equipos", "Un solo contacto para todos los pedidos"))},
			{"create_slide", slide("two_columns", "", nil, titleEl("Nuestra propuesta"),
				bulletsEl("left", "Qué incluye", "Mesa de ayuda por correo y teléfono", "Visita mensual de mantenimiento", "Informe trimestral de incidencias"),
				bulletsEl("right", "Qué no incluye", "Compra de equipos nuevos", "Desarrollo de software a medida"))},
			{"create_slide", slide("table", "Los precios son referenciales; [Pendiente: confirmar vigencia con administración].", nil,
				titleEl("Planes y precios"), manualTable([]string{"Plan", "Equipos", "Respuesta", "Precio mensual (Bs)"}, [][]string{{"Básico", "Hasta 10", "24 horas", "1 200"}, {"Estándar", "Hasta 30", "8 horas", "2 900"}, {"Completo", "Hasta 60", "4 horas", "5 400"}}))},
			{"create_slide", slide("quote", "Usa el testimonio solo con permiso del cliente.", nil,
				quoteEl("Dejamos de perder horas con equipos caídos y ahora sabemos a quién llamar.", "Responsable de administración, cliente anterior"))},
			{"create_slide", slide("closing", "", nil, titleEl("Siguiente paso"), textEl("subtitle", "Una reunión de 30 minutos para ajustar el plan a su operación"))},
		}
		for _, step := range steps {
			if err := env.Call(step.tool, step.input); err != nil {
				return "", err
			}
		}
		return "Preparé la propuesta con las necesidades, el alcance, tres planes y un testimonio.", nil
	}
}

func classDeck() Play {
	return func(env *Env) (string, error) {
		steps := []struct {
			tool  string
			input any
		}{
			{"set_outline", outline("Introducción a las bases de datos relacionales",
				[3]string{"Introducción a las bases de datos relacionales", "cover", "Portada de la clase"},
				[3]string{"Qué es una base de datos", "title_text", "Definición"},
				[3]string{"Tablas, filas y columnas", "two_columns", "Estructura"},
				[3]string{"Una consulta sencilla", "title_text", "SELECT"},
				[3]string{"Para practicar", "closing", "Ejercicio"})},
			{"create_slide", slide("cover", "", nil, titleEl("Introducción a las bases de datos relacionales"), textEl("subtitle", "Clase 1 · Bases de Datos"))},
			{"create_slide", slide("title_text", "Pregunta al curso qué datos guardan hoy en hojas de cálculo.", nil,
				titleEl("Qué es una base de datos"), bulletsEl("body", "", "Un conjunto organizado de datos relacionados", "Un sistema gestor controla el acceso y la integridad", "Varias personas la usan a la vez sin pisarse"))},
			{"create_slide", slide("two_columns", "", nil, titleEl("Tablas, filas y columnas"),
				bulletsEl("left", "Tabla", "Una entidad, como Estudiante", "Cada fila es un registro", "Cada columna es un atributo"),
				bulletsEl("right", "Claves", "La clave primaria identifica la fila", "La clave foránea relaciona dos tablas"))},
			{"create_slide", slide("title_text", "Escribe la consulta en la pizarra y pide predecir el resultado.", nil,
				titleEl("Una consulta sencilla"), bulletsEl("body", "", "SELECT nombre FROM estudiante WHERE semestre = 3", "Devuelve solo los nombres del tercer semestre", "Se puede ordenar con ORDER BY"))},
			{"create_slide", slide("closing", "", nil, titleEl("Para practicar"), textEl("subtitle", "Diseña dos tablas para una biblioteca y relaciónalas"))},
		}
		for _, step := range steps {
			if err := env.Call(step.tool, step.input); err != nil {
				return "", err
			}
		}
		return "Armé la clase con la definición, la estructura de las tablas, una consulta y un ejercicio.", nil
	}
}
