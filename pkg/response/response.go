package response

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	TraceID string `json:"trace_id,omitempty"`
}

type Envelope[T any] struct {
	Success bool          `json:"success"`
	Data    T             `json:"data,omitempty"`
	Error   *ErrorPayload `json:"error,omitempty"`
}

func SuccessResponse[T any](data T) Envelope[T] {
	return Envelope[T]{
		Success: true,
		Data:    data,
	}
}

func ErrorResponse(code, message, traceID string) Envelope[any] {
	return Envelope[any]{
		Success: false,
		Error: &ErrorPayload{
			Code:    code,
			Message: message,
			TraceID: traceID,
		},
	}
}
