package exception

type NotFoundError struct {
	Message string
}

func NewNotFoundError(message string) *NotFoundError {
	return &NotFoundError{Message: message}
}

func (err *NotFoundError) Error() string {
	return err.Message
}
