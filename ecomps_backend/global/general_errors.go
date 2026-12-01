package global

import "errors"

var (
	ERR_KEY_NOT_FOUND     = errors.New("ERROR: key not found!")
	ERR_ENTRY_EXPIRED     = errors.New("ERROR: entry expired")
	ERR_STRING_EMPTY      = errors.New("ERROR: string is empty!")
	ERR_INVALID_TYPE      = errors.New("ERROR: invalid type")
	ERR_INVALID_LENGTH    = errors.New("ERROR: invalid length")
	ERR_FIELD_NOT_FOUND   = errors.New("ERROR: field not found")
	ERR_TENANT_ID_INVALID = errors.New("ERROR: TenantId invalid")
	ERR_ENV_VAR_NOT_FOUND = errors.New("ERROR: Environment var not found! Key:")
)
