package event

import "errors"

var (
	ErrEventNotFound   = errors.New("event not found")
	ErrSoldOut         = errors.New("no tickets left")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrCmdRepository   = errors.New("unable to command repository")
)
