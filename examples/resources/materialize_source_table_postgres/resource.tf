resource "materialize_source_table_postgres" "postgres_table_from_source" {
  name          = "postgres_table_from_source"
  schema_name   = "public"
  database_name = "materialize"

  source {
    name          = materialize_source_postgres.example.name
    schema_name   = materialize_source_postgres.example.schema_name
    database_name = materialize_source_postgres.example.database_name
  }

  upstream_name        = "postgres_table_name"  # The name of the table in the postgres database
  upstream_schema_name = "postgres_schema_name" # The name of the database in the postgres database

  text_columns = [
    "updated_at"
  ]

  # Leave out upstream constraints you plan to drop in PostgreSQL. Names are
  # case sensitive. Use exclude_all_constraints = true to leave out every one,
  # or exclude_all_not_null_constraints = true to make every column nullable.
  exclude_constraints = [
    "postgres_table_name_pkey"
  ]
}
