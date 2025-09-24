package response

type Success struct {
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

type Error struct {
	Message string `json:"message"`
	Errors  any    `json:"errors,omitempty" swaggertype:"object"`
}
