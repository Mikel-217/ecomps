package startup

import (
	"context"
	"errors"
	"os"

	"ecomps.boobles.cloud/mango/database"
	"ecomps.boobles.cloud/mango/global"
	"ecomps.boobles.cloud/mango/global/constants"
)

func SetupDb(ctx context.Context, d *database.DbService) error {

	basePath := os.Getenv(constants.TableConfigBasePath)

	if basePath == "" {
		return errors.Join(global.ERR_ENV_VAR_NOT_FOUND, errors.New(constants.TableConfigBasePath))
	}

	data, err := os.ReadFile(basePath)

	if err != nil {
		return err
	}

	if _, err := d.ExecSqlStatment(ctx, string(data), []any{}); err != nil {
		return err
	}

	return nil
}
