package response

type Success struct {
	Data    any    `json:"data,omitempty"`
	Message string `json:"message"`
}

type Error struct {
	Message string      `json:"message"`
	Errors  interface{} `json:"errors,omitempty" swaggertype:"object"`
}
