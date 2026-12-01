package global

import "errors"

var (
	ERR_TOO_MUCH_RETURN = errors.New("ERROR: func returned too much data")
	ERR_NO_DATA_FOUND   = errors.New("ERROR: failed getting item")
)
