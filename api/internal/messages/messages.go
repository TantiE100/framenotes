package messages

const (
	ProjectNotFound = "Proyecto no encontrado."
	VersionNotFound = "Versión no encontrada."
	CommentNotFound = "Comentario no encontrado."
	RouteNotFound   = "Ruta no encontrada."

	InvalidJSON    = "El cuerpo de la petición no es JSON válido."
	WrongFieldType = "El cuerpo de la petición tiene campos con un tipo incorrecto."
	BodyTooLarge   = "El cuerpo de la petición es demasiado grande."
	Internal       = "Error interno del servidor."

	InvalidText       = "El texto es obligatorio y admite hasta 2000 caracteres."
	InvalidFrame      = "El cuadro debe ser un entero mayor o igual a 0."
	InvalidAuthor     = "El autor es obligatorio."
	InvalidRole       = `El perfil debe ser "client" o "editor".`
	InvalidStrokes    = "El dibujo no tiene un formato válido."
	MissingDecisionBy = `Falta el nombre de quien decide ("by").`
	MissingResolved   = `Falta "resolved" (booleano).`

	EmptyMessage   = "El mensaje no puede estar vacío."
	MessageTooLong = "El mensaje supera los 2000 caracteres."

	AssistantNotConfigured = "El asistente no está configurado: falta ANTHROPIC_API_KEY en api/.env."
	AssistantInvalidKey    = "La clave de Anthropic no es válida."
	AssistantRateLimited   = "El asistente está saturado. Intenta de nuevo en unos segundos."
	AssistantFailed        = "El asistente no pudo responder: "
	AssistantUnreachable   = "No se pudo conectar con Anthropic."
	AssistantEmptyReply    = "El asistente devolvió una respuesta vacía."

	ChatReady      = "configurado"
	ChatMissingKey = "sin ANTHROPIC_API_KEY"
)
