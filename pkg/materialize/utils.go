package materialize

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// isUndefinedObject reports whether err is Postgres undefined_table or
// undefined_column. Materialize versions that predate a catalog view the
// provider reads fail this way, which lets callers degrade gracefully without
// also swallowing genuine query failures.
func isUndefinedObject(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	switch pgErr.SQLState() {
	case "42P01", "42703":
		return true
	default:
		return false
	}
}

// IsDependentObjectsStillExist reports whether err is SQLSTATE 2BP01, returned
// when an object cannot be dropped because other objects still depend on it.
func IsDependentObjectsStillExist(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.SQLState() == "2BP01"
}

func QuoteString(input string) string {
	return "'" + strings.Replace(input, "'", "''", -1) + "'"
}

func QuoteIdentifier(input string) string {
	return `"` + strings.Replace(input, `"`, `""`, -1) + `"`
}

// QuoteIdentifiers quotes each identifier and joins them with ", ".
func QuoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = QuoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

// QuoteColumnName quotes a column name so Materialize keeps it as written. A
// name already wrapped in double quotes is passed through unchanged, since
// quoting inside the value was the only way to keep case before names were
// quoted here.
func QuoteColumnName(name string) string {
	if len(name) >= 2 && strings.HasPrefix(name, `"`) && strings.HasSuffix(name, `"`) {
		return name
	}
	return QuoteIdentifier(name)
}

func QualifiedName(fields ...string) string {
	var o []string
	for _, f := range fields {
		c := QuoteIdentifier(f)
		o = append(o, c)
	}

	q := strings.Join(o[:], ".")
	return q
}

func GetSliceValueString(attrName string, v []interface{}) ([]string, error) {
	var o []string
	for _, item := range v {
		str, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("value %v of attribute %s cannot be converted to string", item, attrName)
		}
		o = append(o, str)
	}
	return o, nil
}

func GetSliceValueInt(v []interface{}) []int {
	var o []int
	for _, i := range v {
		o = append(o, i.(int))
	}
	return o
}

// StringArray is a custom type that wraps []string and provides
// compatibility with PostgreSQL text[] arrays using pgx.
// It replaces pq.StringArray, which the pgx driver cannot scan into or encode from.
type StringArray []string

// Scan implements the sql.Scanner interface for StringArray.
// It allows scanning PostgreSQL text[] arrays into a []string slice.
func (a *StringArray) Scan(src interface{}) error {
	if src == nil {
		*a = nil
		return nil
	}

	var buf []byte
	switch s := src.(type) {
	case []byte:
		buf = s
	case string:
		buf = []byte(s)
	default:
		return fmt.Errorf("cannot scan %T into StringArray", src)
	}

	var elements []string
	m := pgtype.NewMap()
	if err := m.Scan(pgtype.TextArrayOID, pgtype.TextFormatCode, buf, &elements); err != nil {
		return err
	}

	*a = elements
	return nil
}

// Value implements the driver.Valuer interface for StringArray.
// It allows converting a []string slice into a PostgreSQL text[] array.
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}

	m := pgtype.NewMap()
	buf, err := m.Encode(pgtype.TextArrayOID, pgtype.TextFormatCode, []string(a), nil)
	if err != nil {
		return nil, err
	}

	return string(buf), nil
}
