package errors

type ConstError string

const (
	APIKeyInvalid  ConstError = "api key invalid"
	InvalidRequest ConstError = "invalid request"
)

func (c ConstError) Error() string {
	return string(c)
}
