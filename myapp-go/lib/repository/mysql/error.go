package mysql

import (
	"errors"
	"regexp"

	mysqldrv "github.com/go-sql-driver/mysql"

	"com.example.myapp/lib/repository"
)

var duplicateEntryReg = regexp.MustCompile("Duplicate entry '(.+)' for key '.+'")

// extractDuplicateEntryValue parses specific error message
// in order to extract the value that is duplicated.
func extractDuplicateEntryValue(err error) string {
	matches := duplicateEntryReg.FindStringSubmatch(err.Error())
	if len(matches) > 1 {
		return matches[1]
	}

	return ""
}

// toDuplicateError tries to convert the MySQL specific error
// to [repository.ErrDuplicate], if possible.
func toDuplicateError(err error) error {
	if sqlErr, ok := errors.AsType[*mysqldrv.MySQLError](err); ok && sqlErr.Number == 1062 { // duplicate entry
		return repository.ErrDuplicate{Value: extractDuplicateEntryValue(err)}
	}

	return err
}
