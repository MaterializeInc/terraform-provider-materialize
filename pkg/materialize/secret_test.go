package materialize

import (
	"bytes"
	"errors"
	"log"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

// https://materialize.com/docs/sql/create-secret/

var secret = MaterializeObject{Name: "secret", SchemaName: "schema", DatabaseName: "database"}

func TestSecretCreate(t *testing.T) {
	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		mock.ExpectExec(
			`CREATE SECRET "database"."schema"."secret" AS 'c2VjcmV0Cg';`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		b := NewSecretBuilder(db, secret)
		b.Value(`c2VjcmV0Cg`)

		if err := b.Create(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretCreateEscapedValue(t *testing.T) {
	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		mock.ExpectExec(
			`CREATE SECRET "database"."schema"."secret" AS 'c2Vjcm''V0Cg';`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		b := NewSecretBuilder(db, secret)
		b.Value(`c2Vjcm'V0Cg`)

		if err := b.Create(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretRename(t *testing.T) {
	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		mock.ExpectExec(
			`ALTER SECRET "database"."schema"."secret" RENAME TO "new_secret";`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		b := NewSecretBuilder(db, secret)

		if err := b.Rename("new_secret"); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretUpdateValue(t *testing.T) {
	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		mock.ExpectExec(
			`ALTER SECRET "database"."schema"."secret" AS 'c2VjcmV0Cgdd';`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		b := NewSecretBuilder(db, secret)

		if err := b.UpdateValue(`c2VjcmV0Cgdd`); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretUpdateEscapedValue(t *testing.T) {
	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		mock.ExpectExec(
			`ALTER SECRET "database"."schema"."secret" AS 'c2Vjcm''V0Cgdd';`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		b := NewSecretBuilder(db, secret)

		if err := b.UpdateValue(`c2Vjcm'V0Cgdd`); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretDrop(t *testing.T) {
	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		mock.ExpectExec(
			`DROP SECRET "database"."schema"."secret";`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		if err := NewSecretBuilder(db, secret).Drop(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretErrorsDoNotLogValues(t *testing.T) {
	var logs bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)

	withMockDb(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
		err := errors.New("permission denied")
		mock.ExpectExec("CREATE SECRET").WillReturnError(err)
		mock.ExpectExec("ALTER SECRET").WillReturnError(err)

		b := NewSecretBuilder(db, secret)
		require.ErrorIs(t, b.Value("test-create-value").Create(), err)
		require.ErrorIs(t, b.UpdateValue("test-update-value"), err)
		require.NoError(t, mock.ExpectationsWereMet())
		require.NotContains(t, logs.String(), "test-create-value")
		require.NotContains(t, logs.String(), "test-update-value")
	})
}
