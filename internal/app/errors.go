package app

type HttpError struct {
	Status int
	Msg    string
}

func NewHttpError(status int, msg string) *HttpError {
	return &HttpError{Status: status, Msg: msg}
}

func (e *HttpError) Error() string {
	return e.Msg
}

func HandleError(ctx *Context, err error) {
	if httpErr, ok := err.(*HttpError); ok {
		ctx.JSON(httpErr.Status, map[string]string{"error": httpErr.Msg})
		return
	}

	ctx.JSON(500, map[string]string{"error": err.Error()})
}
