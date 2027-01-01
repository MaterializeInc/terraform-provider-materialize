# Changelog

## 0.11.17 - 2027-01-01

### Bug Fixes

* Fixed the `materialize_*_grant_default_privilege` resources ignoring `database_name` and `schema_name` since v0.11.1 [#1007](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1007). The default privilege was granted on all databases and schemas instead of the configured one. After upgrading, `terraform plan` shows these grants as replaced: the unscoped grant is revoked and a scoped one is created.
* Fixed importing object grants such as `materialize_table_grant` and `materialize_cluster_grant`. The grant was dropped from state right after the import because its privilege, role and object names were not restored [#996](https://github.com/MaterializeInc/terraform-provider-materialize/pull/996). The import now reads them from the catalog and fails with a clear error if the role does not hold the privilege.
* Made `alias` required in the `include_header` block of `materialize_source_table_webhook` and `materialize_source_webhook` [#1004](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1004). Materialize only accepts `INCLUDE HEADER` with a column name, so a header without an alias passed `terraform plan` and then failed during `terraform apply` with a SQL syntax error.
* Stopped writing the full SQL statement to the debug log when it fails, so values such as secrets no longer end up in the logs. The database error is still returned [#994](https://github.com/MaterializeInc/terraform-provider-materialize/pull/994).

### Misc

* Fixed the `materialize_role` example, whose `admin_user` role could not log in without `login = true`, and the `materialize_source_table_mysql` examples, which used `ignore_columns` instead of `exclude_columns` [#1005](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1005).
* Bumped `github.com/hashicorp/terraform-plugin-sdk/v2` to 2.41.1 and `github.com/jackc/pgx/v5` to 5.14.0, among other dependency updates [#1002](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1002).
* Routine dependency updates: [#989](https://github.com/MaterializeInc/terraform-provider-materialize/pull/989), [#1000](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1000), [#1001](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1001), [#1003](https://github.com/MaterializeInc/terraform-provider-materialize/pull/1003).

## 0.11.16 - 2026-12-14

### Features

* Added `exclude_all_not_null_constraints` to `materialize_source_table_postgres`, mapping to `EXCLUDE ALL NOT NULL CONSTRAINTS` on `CREATE TABLE ... FROM SOURCE` (Materialize v26.47+). Also corrected the `exclude_constraints` description, which only accepts `PRIMARY KEY` and `UNIQUE` constraint names. [#987](https://github.com/MaterializeInc/terraform-provider-materialize/pull/987)

### Misc

* Bumped `golang.org/x/crypto` to 0.60.0 and `golang.org/x/net` to 0.64.0, together with the other `golang.org/x` packages, to clear security advisories [#979](https://github.com/MaterializeInc/terraform-provider-materialize/pull/979), [#986](https://github.com/MaterializeInc/terraform-provider-materialize/pull/986).
* Routine dependency updates: [#982](https://github.com/MaterializeInc/terraform-provider-materialize/pull/982), [#983](https://github.com/MaterializeInc/terraform-provider-materialize/pull/983).

## 0.11.15 - 2026-11-11

### Bug Fixes

* Fixed `materialize_source_kafka`, `materialize_source_postgres`, `materialize_source_mysql` and `materialize_source_sqlserver` reporting the old `size` while the source's cluster is being resized. They now report the target size, as the load generator and webhook sources already did. [#967](https://github.com/MaterializeInc/terraform-provider-materialize/pull/967)
* Fixed sources keeping the old `size` until the next refresh when a resize of their cluster finished during the read. The in-flight resize is now looked up before the source, as `materialize_cluster` already does. [#968](https://github.com/MaterializeInc/terraform-provider-materialize/pull/968)
* Fixed `materialize_source_kafka` not reading back `kafka_connection` after create and update. [#968](https://github.com/MaterializeInc/terraform-provider-materialize/pull/968)

### Misc

* Bumped `golang.org/x/net` to 0.62.0, together with the other `golang.org/x` packages [#975](https://github.com/MaterializeInc/terraform-provider-materialize/pull/975), and `github.com/yuin/goldmark` to 1.7.17 [#973](https://github.com/MaterializeInc/terraform-provider-materialize/pull/973), to clear security advisories.
* Moved dependency updates from Dependabot to Renovate [#972](https://github.com/MaterializeInc/terraform-provider-materialize/pull/972).
* Routine dependency updates: [#970](https://github.com/MaterializeInc/terraform-provider-materialize/pull/970).

## 0.11.14 - 2026-11-04

### Bug Fixes

* Fixed `terraform destroy` failing to drop a `materialize_index` with SQLSTATE `2BP01` when a materialized view or index that reads from it is dropped in the same run. Materialize versions that refuse to drop an index other objects still read from return that error, and Terraform drops those objects in parallel because the configuration does not link them. The provider now retries the drop for up to a minute while they go. [#952](https://github.com/MaterializeInc/terraform-provider-materialize/pull/952)
* Fixed `materialize_index` planning a replacement on every run when its key columns are in a different order than in the indexed object, for example an index on `(b, a)` over columns `(a, b)` [#955](https://github.com/MaterializeInc/terraform-provider-materialize/pull/955). The key columns were read back in the order of the object's columns; they now keep the order of the index key.

### Misc

* Documented how to replace a `materialize_index` that a materialized view or another index reads from: Materialize does not drop such an index and Terraform cannot see that link, so the readers need `lifecycle { replace_triggered_by = [materialize_index.<name>.id] }`, which also makes `terraform destroy` drop them before the index. The error for that case now includes this hint. [#953](https://github.com/MaterializeInc/terraform-provider-materialize/pull/953)
* Documented how to replace one of two indexes on the same object, and the hint on that error now also says what to do when the index is removed or its readers are not managed by Terraform [#964](https://github.com/MaterializeInc/terraform-provider-materialize/pull/964).

## 0.11.13 - 2026-10-29

### Bug Fixes

* Fixed `materialize_table` planning a replacement of every table with a column that has no default, on Materialize versions where `mz_columns.default` reports such a column as SQL NULL instead of `'NULL'` [#959](https://github.com/MaterializeInc/terraform-provider-materialize/pull/959). An unreviewed apply would drop the table and its data. SQL NULL is now read as no default, which works on both older and newer Materialize versions.

## 0.11.12 - 2026-10-28

### Misc

* The provider now reads and enables regions through the global Cloud API (`/api/region/{cloud_provider}/{region}`) instead of the per-region Region API, which Materialize Cloud is removing. Earlier provider versions will stop working in Cloud mode once that API is gone, so upgrade to this release or later. The `url` attribute of the `materialize_region` data source is no longer used and will be empty once Materialize Cloud stops returning it [#957](https://github.com/MaterializeInc/terraform-provider-materialize/pull/957).

## 0.11.11 - 2026-10-13

### Bug Fixes

* Marked `oidc_secret` on `materialize_sso_config` as sensitive, so the OIDC client secret no longer appears in plan and apply output, including CI logs [#946](https://github.com/MaterializeInc/terraform-provider-materialize/pull/946).
* Fixed `materialize_source_kafka` and `materialize_source_table_kafka` accepting an upsert or Debezium envelope without `key_format` [#949](https://github.com/MaterializeInc/terraform-provider-materialize/pull/949). Materialize rejects that unless the value format is Avro or Protobuf, which take the key schema from the schema registry, so it failed at apply; it is now rejected at plan time. Also fixed the source table guide, whose Kafka examples used a `source_name` attribute that does not exist and an upsert envelope without a key format.
* Fixed `materialize_source_table_kafka` accepting `format` together with `key_format` or `value_format` [#948](https://github.com/MaterializeInc/terraform-provider-materialize/pull/948). Materialize takes either `FORMAT` or `KEY FORMAT ... VALUE FORMAT`, so this failed at apply with a syntax error; it is now rejected at plan time, matching `materialize_source_kafka`.
* Fixed `materialize_source_kafka` accepting `format` together with `key_format` or `value_format`, and `key_format` or `value_format` on its own [#947](https://github.com/MaterializeInc/terraform-provider-materialize/pull/947). Materialize takes either `FORMAT` or `KEY FORMAT ... VALUE FORMAT`, so these failed at apply with a syntax error; they are now rejected at plan time.
* Fixed `materialize_table` column names that are not plain lower case [#937](https://github.com/MaterializeInc/terraform-provider-materialize/pull/937). Names were sent unquoted, so a mixed-case name folded to lower case and planned a replacement on every run, a comment on it failed during create, and a name with a space or other special character was a syntax error. Names are now quoted and kept as written; a name already wrapped in quotes in the configuration is still passed through unchanged.

### Misc

* Documented how `key` on `materialize_sink_kafka` and `materialize_sink_iceberg` treats case: column names are sent unquoted and fold to lower case, and a case-sensitive column is referenced by including the quotes in the value, for example `key = ["\"TenantId\""]` [#936](https://github.com/MaterializeInc/terraform-provider-materialize/pull/936).
* Clarified the `nullable` column option on `materialize_table` (`true` adds `NOT NULL`) and the difference between `materialize_user` (Materialize Cloud) and `materialize_role` (the login itself in self-managed Materialize, via password or SSO) [#938](https://github.com/MaterializeInc/terraform-provider-materialize/pull/938).

## 0.11.10 - 2026-09-29

### Features

* Added `exclude_constraints` and `exclude_all_constraints` to `materialize_source_table_postgres`, mapping to `EXCLUDE CONSTRAINTS` and `EXCLUDE ALL CONSTRAINTS` on `CREATE TABLE ... FROM SOURCE` [#931](https://github.com/MaterializeInc/terraform-provider-materialize/pull/931). Leaving a constraint out of the table lets it be dropped upstream without stalling the source. Requires Materialize v26.42 or later.
* `materialize_connection_iceberg_catalog` now supports `catalog_type = "rest"` for any Iceberg REST catalog, including Databricks Unity Catalog [#934](https://github.com/MaterializeInc/terraform-provider-materialize/pull/934), with `credential` (a secret or text holding `<client_id>:<client_secret>`), `oauth2_server_url`, `scope` and `access_delegation`. `warehouse` and `aws_connection` are now optional since a REST catalog does not need them.
* `materialize_sink_iceberg` gained `mode`, which defaults to `upsert` and accepts `append` for tables that only take appends, such as Databricks Unity Catalog [#934](https://github.com/MaterializeInc/terraform-provider-materialize/pull/934). `key` is now optional: the plan requires it for `upsert` and rejects it for `append`. `aws_connection` is deprecated and optional, as the sink inherits storage credentials from the catalog connection; removing it from a configuration does not recreate the sink. The mode is read back from the catalog so imports pick it up.

### Bug Fixes

* Fixed `materialize_cluster` occasionally reporting the old `size` and `replication_factor` right after an `ALTER CLUSTER`, which showed up as a non-empty plan straight after an apply [#930](https://github.com/MaterializeInc/terraform-provider-materialize/pull/930). The read fetched `mz_clusters` before checking for an in-flight reconfiguration, so a reconfiguration that finalized between the two reads was missed. The in-flight check now comes first.

### Misc

* Fixed the `materialize_scim_group_roles` example to match SCIM-provisioned groups, which Frontegg reports as `managed_by = "scim2"` rather than `"scim"` [#935](https://github.com/MaterializeInc/terraform-provider-materialize/pull/935).
* Fixed the sqlserver test fixture staying unhealthy for the whole healthcheck budget, which intermittently failed the acceptance and integration jobs with `container sqlserver is unhealthy` [#933](https://github.com/MaterializeInc/terraform-provider-materialize/pull/933). Two causes: `sqlservr` sometimes crashed a moment after starting and the backgrounded process was never noticed, and `sys.dm_server_services` reported SQL Server Agent as running before it could accept jobs, so enabling CDC failed with error 14258. The entrypoint now restarts a crashed server, probes the Agent by adding a throwaway job, and enables CDC on any fixture table still untracked after the bootstrap.

## 0.11.9 - 2026-09-24

### Features

* Added `materialize_organization_role` for managing custom, tenant-scoped organization roles in Materialize Cloud [#925](https://github.com/MaterializeInc/terraform-provider-materialize/pull/925). A role copies the permissions of a base role (`Member` by default) or takes an explicit `permission_ids` set, and supports update, import and deletion. The two built-in roles cannot be managed with it.
* `materialize_scim_group_roles` now supports custom organization roles alongside `Admin` and `Member` [#924](https://github.com/MaterializeInc/terraform-provider-materialize/pull/924). The role lookup reads every page and keeps custom role names intact, the full role set is reconciled on create and update, changing `group_id` replaces the mapping, and a group that SCIM has not provisioned yet reports a clear error.

### Bug Fixes

* Fixed `materialize_scim_group`, `materialize_scim_group_users` and `materialize_scim_config` failing to refresh or destroy once the object had been removed in Frontegg [#929](https://github.com/MaterializeInc/terraform-provider-materialize/pull/929). A 404 on read now removes the resource from state instead of failing the plan, other errors no longer clear the id, and delete treats an already missing object as done.

### Misc

* Removed the MinIO fixture from the compose stack [#927](https://github.com/MaterializeInc/terraform-provider-materialize/pull/927). MinIO deleted its images from Docker Hub and quay.io, which failed every job that starts the full stack, and nothing in the tests ever connected to it: the Iceberg connections are created with `validate = false` and the sink DDL does not contact an `s3tablesrest` catalog.
* Bumped `google.golang.org/grpc` to 1.83.2 [#926](https://github.com/MaterializeInc/terraform-provider-materialize/pull/926), which clears three advisories reachable from the provider: an xDS denial of service, an HTTP/2 heap exhaustion, and a server panic on missing authority headers.
* Moved the database driver from `pgx/v4` to `pgx/v5` [#923](https://github.com/MaterializeInc/terraform-provider-materialize/pull/923). This drops `pgproto3/v2`, which carries an unfixed denial of service advisory (CVE-2026-32286), and clears the `pgx/v4` SQL injection advisory (CVE-2026-41889). Neither has a fix on the v4 line.
* The connection string now percent-encodes spaces instead of writing them as `+` [#923](https://github.com/MaterializeInc/terraform-provider-materialize/pull/923). The `options` parameter carries the transaction isolation setting, and a `+` there was read back literally, so the setting was dropped and reads could miss writes the provider had just made.

## 0.11.8 - 2026-09-11

### Bug Fixes

* Fixed `materialize_cluster_grant` wanting to recreate a grant after a cluster swap [#917](https://github.com/MaterializeInc/terraform-provider-materialize/pull/917). The grant addresses its cluster by name but stored the catalog id, so a blue/green deploy left the id pointing at a dropped cluster. The read now re-resolves the id from `cluster_name`.
* Fixed a revoked grant staying in state [#917](https://github.com/MaterializeInc/terraform-provider-materialize/pull/917). The grant, system privilege and default privilege reads each cleared the id when the privilege was no longer present, but set it again before returning, so the next plan saw no drift and the grant was never recreated.
* Fixed grants to `PUBLIC` never matching on read [#917](https://github.com/MaterializeInc/terraform-provider-materialize/pull/917). `PUBLIC` has no row in `mz_roles` and its privileges come back with an empty grantee, so they were never keyed under the id the grant resources use.
* Fixed `ALTER CLUSTER` failing when `wait_until_ready` is enabled and the change was one Materialize does not allow waiting on, such as `replication_factor` or `auto_scaling_strategy` [#915](https://github.com/MaterializeInc/terraform-provider-materialize/pull/915). `WAIT UNTIL READY` is now only sent alongside a `size`, `availability_zones` or introspection change. Other changes are applied without waiting, and a warning is emitted so the skipped wait is visible.

### Misc

* Fixed the sqlserver test fixture racing SQL Server Agent, which intermittently failed the integration jobs with an unhealthy container [#916](https://github.com/MaterializeInc/terraform-provider-materialize/pull/916). The integration workflows now also run when `compose.yaml` or their own definition changes, and dump container logs on failure.

## 0.11.7 - 2026-08-24

### Bug Fixes

* Fixed `snapshot = false` being ignored on `materialize_sink_kafka` [#898](https://github.com/MaterializeInc/terraform-provider-materialize/pull/898): the value is now passed through to `CREATE SINK` instead of falling back to the server default of `SNAPSHOT = true`.
* Stopped the debug log from including the app password and access token when the Frontegg token is refreshed [#899](https://github.com/MaterializeInc/terraform-provider-materialize/pull/899).
* Fixed a leaked HTTP connection on every failed Frontegg API call, and app passwords that are not exactly 64 hexadecimal characters are now rejected with a clear error instead of failing authentication later [#899](https://github.com/MaterializeInc/terraform-provider-materialize/pull/899).
* Fixed transient query failures being reported as an absent `auto_scaling_strategy` or an absent in-flight resize on `materialize_cluster` and `materialize_source_*` reads [#900](https://github.com/MaterializeInc/terraform-provider-materialize/pull/900). Only a genuinely missing catalog view (older Materialize versions) is now treated as "not configured".
* Fixed identifiers and literals that were hand-quoted when generating SQL [#901](https://github.com/MaterializeInc/terraform-provider-materialize/pull/901), so ownership roles, system parameters, default privilege database and schema qualifiers, resize sizes, CSV delimiters and Protobuf message names now escape correctly instead of producing invalid statements.
* Fixed a data race on the Frontegg access token that could corrupt the shared HTTP client when Terraform ran resource operations in parallel, and stopped concurrent operations from each firing their own token request when the token expired [#906](https://github.com/MaterializeInc/terraform-provider-materialize/pull/906).
* Every Frontegg and Cloud API request now has a 30 second timeout. Previously an unresponsive endpoint could hang a plan or apply indefinitely [#906](https://github.com/MaterializeInc/terraform-provider-materialize/pull/906).
* Reads now match "not found" with `errors.Is`, so a wrapped `sql.ErrNoRows` correctly removes the resource from state instead of failing the plan [#902](https://github.com/MaterializeInc/terraform-provider-materialize/pull/902).
* When a resource is created but its ownership or comment cannot be applied, a failed cleanup drop is now reported as a warning instead of silently leaving an orphaned object behind [#902](https://github.com/MaterializeInc/terraform-provider-materialize/pull/902).
* An unexpected provider meta type now returns an error instead of panicking [#902](https://github.com/MaterializeInc/terraform-provider-materialize/pull/902).

### Misc

* CI now runs the unit tests under the race detector without retrying failures, enforces the coverage threshold, and runs `go vet` and `golangci-lint` on pull requests [#904](https://github.com/MaterializeInc/terraform-provider-materialize/pull/904).
* Bumped the Go toolchain to 1.27 [#909](https://github.com/MaterializeInc/terraform-provider-materialize/pull/909), [#910](https://github.com/MaterializeInc/terraform-provider-materialize/pull/910), which required updating the `golang.org/x` packages to a version that builds against it [#911](https://github.com/MaterializeInc/terraform-provider-materialize/pull/911).
* The role builder now holds its optional `superuser` flag as a pointer rather than a second boolean [#905](https://github.com/MaterializeInc/terraform-provider-materialize/pull/905).
* Routine dependency updates: [#896](https://github.com/MaterializeInc/terraform-provider-materialize/pull/896), [#907](https://github.com/MaterializeInc/terraform-provider-materialize/pull/907), [#908](https://github.com/MaterializeInc/terraform-provider-materialize/pull/908).

## 0.11.6 - 2026-07-24

### Features

* **Cluster autoscaling (hydration burst)** [#892](https://github.com/MaterializeInc/terraform-provider-materialize/pull/892): Added an `auto_scaling_strategy` block to `materialize_cluster` so managed clusters can burst to a larger `hydration_size` while they have un-hydrated objects, then return to their steady size. Supports create, alter, reset, and best-effort read-back from `mz_internal.mz_cluster_auto_scaling_strategies`.

### Bug Fixes

* Fixed cluster and source size/replication-factor drift under Materialize v26.34+ [#892](https://github.com/MaterializeInc/terraform-provider-materialize/pull/892): resizes are now graceful and proceed in the background, so `materialize_cluster` and `materialize_source_*` reads reflect the target of an in-flight resize instead of the stale pre-resize values. Apply stays non-blocking; use `wait_until_ready` to block on completion.

### Misc

* Bumped the Go toolchain to 1.26 [#887](https://github.com/MaterializeInc/terraform-provider-materialize/pull/887).
* Hardened the integration suite for Materialize v26.34: renamed the reserved `user` role fixture [#893](https://github.com/MaterializeInc/terraform-provider-materialize/pull/893), fixed the flaky SQL Server CDC bootstrap race [#895](https://github.com/MaterializeInc/terraform-provider-materialize/pull/895), and updated listener configs for the per-route-group `allowed_roles` schema [#889](https://github.com/MaterializeInc/terraform-provider-materialize/pull/889).
* Routine dependency updates: [#883](https://github.com/MaterializeInc/terraform-provider-materialize/pull/883), [#884](https://github.com/MaterializeInc/terraform-provider-materialize/pull/884), [#885](https://github.com/MaterializeInc/terraform-provider-materialize/pull/885), [#886](https://github.com/MaterializeInc/terraform-provider-materialize/pull/886), [#888](https://github.com/MaterializeInc/terraform-provider-materialize/pull/888), [#890](https://github.com/MaterializeInc/terraform-provider-materialize/pull/890), [#891](https://github.com/MaterializeInc/terraform-provider-materialize/pull/891).

## 0.11.5 - 2026-06-26

### Features

* **Wildcard broker matching rules for Kafka PrivateLink connections** [#881](https://github.com/MaterializeInc/terraform-provider-materialize/pull/881): Added a `broker_matching_rule` block to `materialize_connection_kafka` for per-availability-zone PrivateLink routing of dynamically discovered brokers (e.g. Confluent Cloud), gated server-side by the `enable_kafka_broker_matching_rules` feature.

## 0.11.4 - 2026-06-22

### Features

* **`create_if_not_exists` for `materialize_role`** [#877](https://github.com/MaterializeInc/terraform-provider-materialize/pull/877): Added an opt-in `create_if_not_exists` argument to `materialize_role` that adopts a role already present in the catalog (for example, one auto-provisioned by SSO/OIDC on first login) instead of failing with `role already exists`, since Materialize has no `CREATE ROLE IF NOT EXISTS`. When the role exists, Terraform takes over managing it and converges the configured attributes; otherwise it creates the role normally.

### Bug Fixes

* Fixed the `password` and `sslmode` schema descriptions [#865](https://github.com/MaterializeInc/terraform-provider-materialize/pull/865).

### Misc

* Routine dependency updates: [#867](https://github.com/MaterializeInc/terraform-provider-materialize/pull/867), [#868](https://github.com/MaterializeInc/terraform-provider-materialize/pull/868), [#869](https://github.com/MaterializeInc/terraform-provider-materialize/pull/869), [#876](https://github.com/MaterializeInc/terraform-provider-materialize/pull/876).

## 0.11.3 - 2026-04-27

### Features

* **Provider `options` configuration** [#859](https://github.com/MaterializeInc/terraform-provider-materialize/pull/859): Added an `options` map to the provider schema that forwards arbitrary Postgres connection options (such as `cluster`, `search_path`, or `oidc_auth_enabled`) through the `options` parameter of the connection string. This unblocks connecting to Self-Managed Materialize with [OIDC/SSO authentication](https://materialize.com/docs/security/self-managed/sso/), which requires `oidc_auth_enabled=true`. The `transaction_isolation` and `application_name` keys are reserved and managed by the provider.

### Bug Fixes

* Added validation that `key_format` and `value_format` must be used together on `materialize_source_table_kafka` [#846](https://github.com/MaterializeInc/terraform-provider-materialize/pull/846).

### Misc

* Refactored Materialize SQL keywords into shared `EntityType` constants [#825](https://github.com/MaterializeInc/terraform-provider-materialize/pull/825).
* Added pre-commit hooks for formatting and docs generation [#828](https://github.com/MaterializeInc/terraform-provider-materialize/pull/828).
* Expanded Dependabot to include GitHub Actions and Docker dependencies [#829](https://github.com/MaterializeInc/terraform-provider-materialize/pull/829).
* Replaced deprecated `archives.format` with `format_overrides` in GoReleaser config [#830](https://github.com/MaterializeInc/terraform-provider-materialize/pull/830).
* Updated CODEOWNERS to reflect new ownership [#840](https://github.com/MaterializeInc/terraform-provider-materialize/pull/840).
* Removed unused localstack service from the local development setup [#851](https://github.com/MaterializeInc/terraform-provider-materialize/pull/851).
* Bumped Go version to 1.25 [#855](https://github.com/MaterializeInc/terraform-provider-materialize/pull/855).
* Fixed flaky Postgres acceptance tests [#856](https://github.com/MaterializeInc/terraform-provider-materialize/pull/856).
* Fixed CI by bumping `tfplugindocs` to v0.25.0 (resolving an expired HashiCorp GPG signing key) and setting `binlog_row_metadata=full` for the MySQL integration container [#861](https://github.com/MaterializeInc/terraform-provider-materialize/pull/861).
* Fixed flaky `TestAccDataSourceSourceTable_basic` test [#862](https://github.com/MaterializeInc/terraform-provider-materialize/pull/862).
* Routine dependency updates: [#831](https://github.com/MaterializeInc/terraform-provider-materialize/pull/831), [#832](https://github.com/MaterializeInc/terraform-provider-materialize/pull/832), [#833](https://github.com/MaterializeInc/terraform-provider-materialize/pull/833), [#834](https://github.com/MaterializeInc/terraform-provider-materialize/pull/834), [#835](https://github.com/MaterializeInc/terraform-provider-materialize/pull/835), [#838](https://github.com/MaterializeInc/terraform-provider-materialize/pull/838), [#839](https://github.com/MaterializeInc/terraform-provider-materialize/pull/839), [#841](https://github.com/MaterializeInc/terraform-provider-materialize/pull/841), [#842](https://github.com/MaterializeInc/terraform-provider-materialize/pull/842), [#848](https://github.com/MaterializeInc/terraform-provider-materialize/pull/848), [#849](https://github.com/MaterializeInc/terraform-provider-materialize/pull/849), [#852](https://github.com/MaterializeInc/terraform-provider-materialize/pull/852), [#853](https://github.com/MaterializeInc/terraform-provider-materialize/pull/853), [#857](https://github.com/MaterializeInc/terraform-provider-materialize/pull/857), [#858](https://github.com/MaterializeInc/terraform-provider-materialize/pull/858), [#863](https://github.com/MaterializeInc/terraform-provider-materialize/pull/863), [#864](https://github.com/MaterializeInc/terraform-provider-materialize/pull/864).

## 0.11.2 - 2026-02-18

### Features

* **Schema `identify_by_name` support** [#824](https://github.com/MaterializeInc/terraform-provider-materialize/pull/824): Added `identify_by_name` parameter to the schema resource to prevent Terraform drift after blue-green deployments. When enabled, schemas are identified by name instead of ID, keeping the resource stable across replacements when the logical schema remains the same.

### Bug Fixes

* Fixed `CREATE ROLE` SQL clause ordering to place all options after a single `WITH` keyword [#823](https://github.com/MaterializeInc/terraform-provider-materialize/pull/823). Previously, the provider generated invalid SQL when using `INHERIT` with `WITH LOGIN/PASSWORD`, producing `CREATE ROLE ... INHERIT WITH LOGIN ...` instead of the correct `CREATE ROLE ... WITH INHERIT LOGIN ...`. Fixes [#780](https://github.com/MaterializeInc/terraform-provider-materialize/issues/780).

### Misc

* Lazy-load Frontegg roles to allow non-admin users to use the provider [#826](https://github.com/MaterializeInc/terraform-provider-materialize/pull/826). Previously, the provider fetched Frontegg roles during initialization, requiring Organization Admin permissions. Roles are now fetched lazily only when needed by SSO-related resources, allowing Organization Members to manage clusters, sources, and other database objects without admin permissions.

## 0.11.1 - 2026-02-17

### Features

* **New `materialize_connection_iceberg_catalog` resource** [#810](https://github.com/MaterializeInc/terraform-provider-materialize/pull/810): Added a dedicated resource for creating Iceberg catalog connections. Fixes [#808](https://github.com/MaterializeInc/terraform-provider-materialize/issues/808).

* **New `materialize_sink_iceberg` resource** [#814](https://github.com/MaterializeInc/terraform-provider-materialize/pull/814): Added a dedicated resource for creating Iceberg catalog sinks. Fixes [#809](https://github.com/MaterializeInc/terraform-provider-materialize/issues/809).

* **Wildcard filter support for role data source** [#820](https://github.com/MaterializeInc/terraform-provider-materialize/pull/820): Added `like_pattern` parameter to the role data source for wildcard filtering of roles. Fixes [#821](https://github.com/MaterializeInc/terraform-provider-materialize/issues/821).

### Bug Fixes

* Fixed role login/superuser drift by using `Computed` instead of `Default` for email roles [#818](https://github.com/MaterializeInc/terraform-provider-materialize/pull/818)

### Misc

* Added webhook tables to migration guide [#805](https://github.com/MaterializeInc/terraform-provider-materialize/pull/805)
* Refactored grant helpers to reduce code duplication [#792](https://github.com/MaterializeInc/terraform-provider-materialize/pull/792)
* Standardized on single PostgreSQL driver (`pgx`) [#807](https://github.com/MaterializeInc/terraform-provider-materialize/pull/807)
* Routine dependency updates: [#816](https://github.com/MaterializeInc/terraform-provider-materialize/pull/816), [#817](https://github.com/MaterializeInc/terraform-provider-materialize/pull/817)

## 0.11.0 - 2026-01-16

### Breaking Changes

* **Deprecated source `table` attributes**: The `table` attribute in the following source resources is now deprecated and optional: `materialize_source_mysql`, `materialize_source_sqlserver`, `materialize_source_kafka`, and `materialize_source_webhook`. These attributes will be removed in a future release. Users should migrate to using the new `materialize_source_table_*` resources for more granular control over individual tables from sources. See the migration guide for detailed instructions. Note that `materialize_source_postgres` was already deprecated in v0.10.0.

### Features

* **New `materialize_source_table_mysql` resource** [#773](https://github.com/MaterializeInc/terraform-provider-materialize/pull/773): Added a dedicated resource for creating individual tables from MySQL sources using the `CREATE TABLE ... FROM SOURCE ...` syntax.

* **New `materialize_source_table_sqlserver` resource** [#776](https://github.com/MaterializeInc/terraform-provider-materialize/pull/776): Added a dedicated resource for creating individual tables from SQL Server sources using the `CREATE TABLE ... FROM SOURCE ...` syntax.

* **New `materialize_source_table_kafka` resource** [#777](https://github.com/MaterializeInc/terraform-provider-materialize/pull/777): Added a dedicated resource for creating individual tables from Kafka sources using the `CREATE TABLE ... FROM SOURCE ...` syntax.

* **New `materialize_source_table_webhook` resource** [#778](https://github.com/MaterializeInc/terraform-provider-materialize/pull/778): Added a dedicated resource for creating individual tables from Webhook sources using the `CREATE TABLE ... FROM WEBHOOK ...` syntax. This resolves issues [#602](https://github.com/MaterializeInc/terraform-provider-materialize/issues/602) and [#686](https://github.com/MaterializeInc/terraform-provider-materialize/issues/686).

* **New data sources for source versioning** [#782](https://github.com/MaterializeInc/terraform-provider-materialize/pull/782), [#779](https://github.com/MaterializeInc/terraform-provider-materialize/pull/779):
  * `materialize_source_table` - Data source for querying source tables
  * `materialize_source_reference` - Data source for querying available source references from `mz_internal.available_source_references`

* **Source reference management** [#779](https://github.com/MaterializeInc/terraform-provider-materialize/pull/779): Added support for `ALTER SOURCE ... REFRESH REFERENCES` to refresh available source references.

  Example usage:

  ```hcl
  # Create a table from a MySQL source
  resource "materialize_source_table_mysql" "example" {
    name          = "orders_table"
    schema_name   = "public"
    database_name = "materialize"

    source {
      name          = materialize_source_mysql.example.name
      schema_name   = materialize_source_mysql.example.schema_name
      database_name = materialize_source_mysql.example.database_name
    }

    upstream_name        = "orders"
    upstream_schema_name = "shop"

    comment = "Orders table from MySQL source"
  }

  # Query available source references
  data "materialize_source_reference" "available" {
    source_name          = materialize_source_mysql.example.name
    source_schema_name   = materialize_source_mysql.example.schema_name
    source_database_name = materialize_source_mysql.example.database_name
  }
  ```

  This source versioning model allows for:
  - Individual management of source tables with their own lifecycle
  - Better control over which tables are exposed from sources
  - Support for the new `CREATE TABLE ... FROM SOURCE ...` syntax
  - Compatibility with Materialize's source versioning features

### Bug Fixes

* Fixed typo in schema description: 'owernship' to 'ownership' [#794](https://github.com/MaterializeInc/terraform-provider-materialize/pull/794)

### Misc

* Added migration guide for source versioning [#775](https://github.com/MaterializeInc/terraform-provider-materialize/pull/775)
* Added missing integration tests for source versioning [#784](https://github.com/MaterializeInc/terraform-provider-materialize/pull/784)
* Refactored ownership and comment helpers to reduce code duplication [#788](https://github.com/MaterializeInc/terraform-provider-materialize/pull/788)
* Added gofmt workflow and formatted Go code [#787](https://github.com/MaterializeInc/terraform-provider-materialize/pull/787)
* Added code coverage reporting [#790](https://github.com/MaterializeInc/terraform-provider-materialize/pull/790)
* Routine dependency updates: [#774](https://github.com/MaterializeInc/terraform-provider-materialize/pull/774)

## 0.10.0 - 2025-12-05

### Breaking Changes

* **Deprecated PostgreSQL source attributes**: The `table`, `text_columns`, and `exclude_columns` attributes in the `materialize_source_postgres` resource are now deprecated in favor of the new `materialize_source_table_postgres` resource. These attributes will be removed in a future release. Users should migrate to using `materialize_source_table_postgres` resources for more granular control over individual tables from PostgreSQL sources.

### Features

* **New `materialize_source_table_postgres` resource**: Added a dedicated resource for creating individual tables from PostgreSQL sources. This provides better control and management of source tables with support for per-table configuration options like `text_columns` and `exclude_columns`.

  Example usage:

  ```hcl
  resource "materialize_source_table_postgres" "postgres_table" {
    name          = "my_table"
    schema_name   = "public"
    database_name = "materialize"

    source {
      name          = materialize_source_postgres.example.name
      schema_name   = materialize_source_postgres.example.schema_name
      database_name = materialize_source_postgres.example.database_name
    }

    upstream_name        = "users"
    upstream_schema_name = "public"

    text_columns    = ["metadata"]
    exclude_columns = ["binary_data"]

    comment = "User table from PostgreSQL source"
  }
  ```

  This new resource allows for:
  - Individual management of source tables with their own lifecycle
  - Per-table `text_columns` configuration for handling unsupported PostgreSQL types
  - Per-table `exclude_columns` configuration for filtering out specific columns

## 0.9.5 - 2025-11-26

### Features

* Added support for `EXCLUDE COLUMNS` attribute in the `materialize_source_postgres` resource. This allows excluding specific columns from tables in PostgreSQL sources, which is useful for filtering out large binary data or sensitive information that doesn't need to be replicated.

  Example usage:

  ```hcl
  resource "materialize_source_postgres" "example" {
    name         = "postgres_source"
    publication  = "mz_source"

    postgres_connection {
      name = "postgres_connection"
    }

    exclude_columns = ["public.posts.binary_data"]

    table {
      upstream_name        = "posts"
      upstream_schema_name = "public"
      name                 = "posts"
    }
  }
  ```

### Misc

* Routine dependency updates: Updated `golang.org/x/crypto` from 0.42.0 to 0.45.0

## 0.9.4 - 2025-11-18

### Features

* Disabled the cluster replica size validation to allow for custom cluster replica sizes on self-managed instances [#764](https://github.com/MaterializeInc/terraform-provider-materialize/pull/764)

## 0.9.3 - 2025-11-17

### Features

* Added support for write-only `password` attribute in the `materialize_role` resource [#759](https://github.com/MaterializeInc/terraform-provider-materialize/pull/759). This allows managing role passwords without exposing them in Terraform state. The `password_wo` attribute provides write-only access to the password field.

  Example usage:

  ```hcl
  resource "materialize_role" "example_role" {
    name        = "secure_user"
    password_wo = var.secure_password
    superuser   = false
  }
  ```

* Added write-only `value_wo` attribute to the `materialize_secret` resource [#757](https://github.com/MaterializeInc/terraform-provider-materialize/pull/757). This enhancement allows secrets to be managed without storing the actual secret value in Terraform state, improving security posture.

  Example usage:

  ```hcl
  resource "materialize_secret" "example_secret" {
    name     = "api_key"
    value_wo = var.api_key_value
  }
  ```

### Misc

* Updated Terraform CLI version to 1.11.4 in Dockerfile [#757](https://github.com/MaterializeInc/terraform-provider-materialize/pull/757)

## 0.9.2 - 2025-11-6

### Features

* Added support for `M.1` cluster replica sizes.

  See: https://materialize.com/blog/introducing-new-materialize-cloud-m.1-clusters/

## 0.9.1 - 2025-10-24

### Features

* Added support for `password` and `superuser` attributes in the `materialize_role` resource [#736](https://github.com/MaterializeInc/terraform-provider-materialize/pull/736). Both of the new attributes are available in self-managed Materialize with password authentication enabled.

  Example usage:

  ```hcl
  resource "materialize_role" "example_role" {
    name      = "admin_user"
    password  = var.admin_password
    superuser = true
  }
  ```

## 0.9.0 - 2025-10-20

### Breaking Changes

* Removed the `COUNTER` and `KEY VALUE` load generator types from the `materialize_source_load_generator` resource. These load generators are no longer supported in Materialize. [#748](https://github.com/MaterializeInc/terraform-provider-materialize/pull/748)

  This change aligns the provider with recent updates to Materialize's new `CREATE TABLE ... FROM SOURCE` model, which simplifies how sources and tables are managed. The removed load generator types were legacy single-output generators that are no longer available in the product.

  The rest of the load generator types (`AUCTION`, `MARKETING`, and `TPCH`) remain supported.

### Misc

* Routine dependency updates: [#749](https://github.com/MaterializeInc/terraform-provider-materialize/pull/749)
* Removed invalid secrets examples from documentation [#745](https://github.com/MaterializeInc/terraform-provider-materialize/pull/745)

## 0.8.22 - 2025-09-18

### Features

* Added support for SQL Server connections and sources [#721](https://github.com/MaterializeInc/terraform-provider-materialize/pull/721)
  * New resource `materialize_connection_sqlserver` for managing SQL Server connections
  * New resource `materialize_source_sqlserver` for creating SQL Server sources

## 0.8.21 - 2025-09-04

### Bug Fixes

* Fix failing disk tests [#739](https://github.com/MaterializeInc/terraform-provider-materialize/pull/739)
* Fix non-constant format string lint errors in SSO resources [#742](https://github.com/MaterializeInc/terraform-provider-materialize/pull/742)

### Misc

* Update Go version to 1.24 [#742](https://github.com/MaterializeInc/terraform-provider-materialize/pull/742)
* Routine dependency updates: [#735](https://github.com/MaterializeInc/terraform-provider-materialize/pull/735), [#734](https://github.com/MaterializeInc/terraform-provider-materialize/pull/734), [#733](https://github.com/MaterializeInc/terraform-provider-materialize/pull/733), [#740](https://github.com/MaterializeInc/terraform-provider-materialize/pull/740)

## 0.8.20 - 2025-08-04

### Bug Fixes

*  Added clear error messages for Frontegg resources in self-hosted mode [#729](https://github.com/MaterializeInc/terraform-provider-materialize/pull/729)

### Misc

* Routine dependency updates: [#731](https://github.com/MaterializeInc/terraform-provider-materialize/pull/731)

## 0.8.19 - 2025-07-25

### Features

* Added `external_id` attribute to the `materialize_connection_aws` resource [#727](https://github.com/MaterializeInc/terraform-provider-materialize/pull/727)

### Misc

* Routine dependency updates: [#725](https://github.com/MaterializeInc/terraform-provider-materialize/pull/725), [#723](https://github.com/MaterializeInc/terraform-provider-materialize/pull/723)

## 0.8.18 - 2025-06-20

### Features

* Added `url` attribute to the `materialize_source_webhook` resource, allowing retrieving the webhook URL after creation [#718](https://github.com/MaterializeInc/terraform-provider-materialize/pull/718)

### Misc
* Routine dependency updates: [#716](https://github.com/MaterializeInc/terraform-provider-materialize/pull/716)

## 0.8.17 - 2025-06-03

### Bug Fixes
* Fixed a bug during `terraform import` for source resources where the connection detail was not being set correctly [#714](https://github.com/MaterializeInc/terraform-provider-materialize/pull/714)
* Fixed a bug in the CI setup to correctly set the `memory_limit` key in `cluster-replica-sizes` [#708](https://github.com/MaterializeInc/terraform-provider-materialize/pull/708)

### Misc
* Routine dependency updates: [#712](https://github.com/MaterializeInc/terraform-provider-materialize/pull/712), [#711](https://github.com/MaterializeInc/terraform-provider-materialize/pull/711), [#709](https://github.com/MaterializeInc/terraform-provider-materialize/pull/709)

## 0.8.16 - 2025-04-03

### Misc

* Upgraded Go version from `1.22.7` to `1.23.6` for improved performance and security fixes [#706](https://github.com/MaterializeInc/terraform-provider-materialize/pull/706)

* Routine dependency updates: [#703](https://github.com/MaterializeInc/terraform-provider-materialize/pull/703), [#704](https://github.com/MaterializeInc/terraform-provider-materialize/pull/704), [#705](https://github.com/MaterializeInc/terraform-provider-materialize/pull/705)

## 0.8.15 - 2025-02-27

### Bug Fixes

* Fixed index column detection in index read query for the `materialize_index` resource [#701](https://github.com/MaterializeInc/terraform-provider-materialize/pull/701)

## 0.8.14 - 2025-02-27

### Bug Fixes

* Fixed state convergence for default indexes in the `materialize_index` resource, by correctly identifying them by their naming pattern [#699](https://github.com/MaterializeInc/terraform-provider-materialize/pull/699)
* In the `materialize_index` resource, made column expressions optional for default indexes, defaulting to the Materialize default behavior for automatically selecting appropriate columns [#699](https://github.com/MaterializeInc/terraform-provider-materialize/pull/699)

### Misc

* Routine dependency updates: [#696](https://github.com/MaterializeInc/terraform-provider-materialize/pull/696), [#695](https://github.com/MaterializeInc/terraform-provider-materialize/pull/695)

## 0.8.13 - 2025-01-21

### Features

* Added support for authenticating with service accounts. [#690](https://github.com/MaterializeInc/terraform-provider-materialize/pull/690)

## 0.8.12 - 2024-12-20

### Features

* Support self-managed instances [#674](https://github.com/MaterializeInc/terraform-provider-materialize/pull/674).
    Now users can configure the provider like this:
    ```hcl
    # Self-managed configuration
    provider "materialize" {
      host     = "localhost"      # Required for self-managed deployments
      port     = 6875             # Optional, defaults to 6875
      database = "materialize"    # Optional, defaults to materialize
      username = "materialize"    # Optional, defaults to materialize
      password = ""               # Optional
      sslmode  = "disable"        # Optional, defaults to require
    }

    # SaaS configuration (unchanged)
    provider "materialize" {
      password       = "materialize_password"
      default_region = "aws/us-east-1"
    }
    ```

### Bug Fixes

* Fix intermittent test failures [#684](https://github.com/MaterializeInc/terraform-provider-materialize/pull/684)
* `materialize_sink_kafka` resource: sort topic config map keys for consistent SQL generation [#677](https://github.com/MaterializeInc/terraform-provider-materialize/pull/677)

### Misc

* Remove outdated feature lifecycle annotations for features that are now Generally Available (GA) [#679](https://github.com/MaterializeInc/terraform-provider-materialize/pull/679)
* Update Redpanda image reference: [#681](https://github.com/MaterializeInc/terraform-provider-materialize/pull/681)
* Routine dependency updates: [#672](https://github.com/MaterializeInc/terraform-provider-materialize/pull/672), [#673](https://github.com/MaterializeInc/terraform-provider-materialize/pull/673), [#678](https://github.com/MaterializeInc/terraform-provider-materialize/pull/678), [#680](https://github.com/MaterializeInc/terraform-provider-materialize/pull/680), [#683](https://github.com/MaterializeInc/terraform-provider-materialize/pull/683)

## 0.8.11 - 2024-11-13

### Features

* Adding a new `materialize_network_policy` resource and data source [#669](https://github.com/MaterializeInc/terraform-provider-materialize/pull/669).

  A network policy allows you to manage access to the system through IP-based rules.

  * Example `materialize_network_policy` resource:

    ```hcl
    resource "materialize_network_policy" "office_policy" {
      name = "office_access_policy"

      rule {
        name      = "new_york"
        action    = "allow"
        direction = "ingress"
        address   = "8.2.3.4/28"
      }

      rule {
        name      = "minnesota"
        action    = "allow"
        direction = "ingress"
        address   = "2.3.4.5/32"
      }

      comment = "Network policy for office locations"
    }
    ```

  * Example `materialize_network_policy` data source:

    ```hcl
    data "materialize_network_policy" "all" {}
    ```

  * Added support for the new `CREATENETWORKPOLICY` system privilege:

    ```hcl
    resource "materialize_role" "test" {
      name = "test_role"
    }

    resource "materialize_grant_system_privilege" "role_createnetworkpolicy" {
      role_name = materialize_role.test.name
      privilege = "CREATENETWORKPOLICY"
    }
    ```

  * An initial `default` network policy will be created.
    This policy allows open access to the environment and can be altered by a `superuser`.
    Use the `ALTER SYSTEM SET network_policy TO 'office_access_policy'` command
    or the `materialize_system_parameter` resource to update the default network policy.

    ```hcl
    resource "materialize_system_parameter" "system_parameter" {
      name  = "network_policy"
      value = "office_access_policy"
    }
    ```

### Bug Fixes

* Updated the cluster and cluster replica query builders to skip `DISK` property for `cc` and `C` clusters as this is enabled by default for those sizes [#671](https://github.com/MaterializeInc/terraform-provider-materialize/pull/671)

### Misc

* Upgrade from `pgx` v3 to v4 [#663](https://github.com/MaterializeInc/terraform-provider-materialize/pull/663)
* Routine dependency updates: [#668](https://github.com/MaterializeInc/terraform-provider-materialize/pull/668), [#667](https://github.com/MaterializeInc/terraform-provider-materialize/pull/667)
* Upgraded Go version from `1.22.0` to `1.22.7` for improved performance and security fixes [#669](https://github.com/MaterializeInc/terraform-provider-materialize/pull/669)
* Added `--bootstrap-builtin-analytics-cluster-replica-size` to the Docker compose file to fix failing tests [#671](https://github.com/MaterializeInc/terraform-provider-materialize/pull/671)

## 0.8.10 - 2024-10-7

### Features

* Add support for `partition_by` attribute in `materialize_sink_kafka` [#659](https://github.com/MaterializeInc/terraform-provider-materialize/pull/659)
  * The `partition_by` attribute accepts a SQL expression used to partition the data in the Kafka sink. Can only be used with `ENVELOPE UPSERT`.
  * Example usage:
  ```hcl
  resource "materialize_sink_kafka" "orders_kafka_sink" {
    name         = "orders_sink"
    kafka_connection {
      name = "kafka_connection"
    }
    topic        = "orders_topic"

    partition_by = "column_name"

    # Additional configuration...
  }
  ```

### Misc

* Set `transaction_isolation` as conneciton option instead of executing a `SET` command [#660](https://github.com/MaterializeInc/terraform-provider-materialize/pull/660)
* Routine dependency updates: [#661](https://github.com/MaterializeInc/terraform-provider-materialize/pull/661)

## 0.8.9 - 2024-09-30

### BugFixes

* Explicitly set `TRANSACTION_ISOLATION` to `STRICT SERIALIZABLE` [#657](https://github.com/MaterializeInc/terraform-provider-materialize/pull/657)
* Fix user not found state status in the `materialize_user` resource [#638](https://github.com/MaterializeInc/terraform-provider-materialize/pull/638)
* Fix Inconsistent Error Handling in `ReadUser` in the `materialize_user` resource [#642](https://github.com/MaterializeInc/terraform-provider-materialize/pull/642)

### Misc

* Update Go version to 1.22 [#650](https://github.com/MaterializeInc/terraform-provider-materialize/pull/650)
* Switched tests to use a stable version of the Rust Frontegg mock service [#653](https://github.com/MaterializeInc/terraform-provider-materialize/pull/653)
* Improve the Cloud Mock Service [#651](https://github.com/MaterializeInc/terraform-provider-materialize/pull/651)
* Disable telemetry in CI [#640](https://github.com/MaterializeInc/terraform-provider-materialize/pull/640)

## 0.8.8 - 2024-08-26

### Features

* Add `wait_until_ready` option to `cluster` resources, which allows graceful cluster reconfiguration (i.e., with no downtime) for clusters with no sources or sinks. [#632](https://github.com/MaterializeInc/terraform-provider-materialize/pull/632)
  * Example usage:
  ```hcl
  resource "materialize_cluster" "cluster" {
    name = var.mz_cluster
    size = "25cc"
    wait_until_ready {
      enabled = true
      timeout = "10m"
      on_timeout = "COMMIT"
    }
  }
  ```

### Misc

* Unify the cluster alter commands [#628](https://github.com/MaterializeInc/terraform-provider-materialize/pull/628)
* Switched tests to use the Rust Frontegg mock service [#634](https://github.com/MaterializeInc/terraform-provider-materialize/pull/634)

## 0.8.7 - 2024-08-15

### Features

* Add support for AWS IAM authentication in `materialize_connection_kafka` [#627](https://github.com/MaterializeInc/terraform-provider-materialize/pull/627)
  * Example usage:
  ```hcl
  # Create an AWS connection for IAM authentication
  resource "materialize_connection_aws" "msk_auth" {
    name                    = "aws_msk"
    assume_role_arn         = "arn:aws:iam::123456789012:role/MaterializeMSK"
  }

  # Create a Kafka connection using AWS IAM authentication
  resource "materialize_connection_kafka" "kafka_msk" {
    name              = "kafka_msk"
    kafka_broker {
      broker = "b-1.your-cluster-name.abcdef.c1.kafka.us-east-1.amazonaws.com:9098"
    }
    security_protocol = "SASL_SSL"
    aws_connection {
      name          = materialize_connection_aws.msk_auth.name
      database_name = materialize_connection_aws.msk_auth.database_name
      schema_name   = materialize_connection_aws.msk_auth.schema_name
    }
  }
  ```

### Bug Fixes

* Fix `materialize_connection_aws` read function issues caused by empty internal table [#630](https://github.com/MaterializeInc/terraform-provider-materialize/pull/630)
* Fix duplicate application name in the provider configuration [#626](https://github.com/MaterializeInc/terraform-provider-materialize/pull/626)

### Misc

* Add more information to import docs for all resources [#623](https://github.com/MaterializeInc/terraform-provider-materialize/pull/623)
* Routine dependency updates: [#631](https://github.com/MaterializeInc/terraform-provider-materialize/pull/631)

## 0.8.6 - 2024-07-31

### Features

* Add new `identify_by_name` option for `materialize_cluster` resource [#618](https://github.com/MaterializeInc/terraform-provider-materialize/pull/618)
  * When set to `true`, the cluster name is used as the Terraform resource ID instead of the internal cluster ID
  * This eliminates the need to update the Terraform state file if a cluster is recreated with the same name but a different ID outside of Terraform (e.g., via the Materialize UI or dbt)
  * The resource now uses the format `region:type:value` for IDs, where type is either "name" or "id"

  Example usage:
  ```hcl
  resource "materialize_cluster" "test_name_as_id" {
    name               = "test_name_as_id"
    size               = "25cc"
    replication_factor = "1"
    identify_by_name   = true # Set to true to use the cluster name as the resource ID
  }
  ```

  Existing `materialize_cluster` resources will be automatically migrated to the new ID format. To use this new feature:

  1. Update your Terraform configuration to `v0.8.6` or later of the Materialize provider.
  1. Run `terraform init` to download the new provider version.
  1. Run `terraform plan` and `terraform refresh` to verify the changes.

  No manual intervention is required for existing resources, but reviewing the plan is recommended to ensure the expected updates are made.

### Misc

* Add `materialize_source_mysql` tests for the `ignore_columns` attribute [#616](https://github.com/MaterializeInc/terraform-provider-materialize/pull/616)
* Extend integration tests to run create resources in two regions different [#614](https://github.com/MaterializeInc/terraform-provider-materialize/pull/614)

## 0.8.5 - 2024-07-22

### Features

* Change cluster option from `REHYDRATION TIME ESTIMATE` to `HYDRATION TIME ESTIMATE` [#603](https://github.com/MaterializeInc/terraform-provider-materialize/pull/603)
* Add support for upsert options error decoding alias [#612](https://github.com/MaterializeInc/terraform-provider-materialize/pull/612):
  ```hcl
  envelope {
    upsert = true
    upsert_options {
      value_decoding_errors {
        inline {
          enabled = true
          alias   = "my_error_col"
        }
      }
    }
  }
  ```

### Misc

* Update Terraform docs examples [#613](https://github.com/MaterializeInc/terraform-provider-materialize/pull/613)

## 0.8.4 - 2024-07-15

### Features

* Add support for adding and removing subsources for the `materialize_source_mysql` resource [#604](https://github.com/MaterializeInc/terraform-provider-materialize/pull/604)
* Allow the `roles` attribute for the `materialize_user` resource to be updated without `forceNew` [#610](https://github.com/MaterializeInc/terraform-provider-materialize/pull/610)
* Add `key_compatibility_level` and `value_compatibility_level` attributes to the
  `materialize_sink_kafka` resource [#600](https://github.com/MaterializeInc/terraform-provider-materialize/pull/600)
* Add `progress_topic_replication_factor` attribute to the `materialize_connection_kafka` resource [#598](https://github.com/MaterializeInc/terraform-provider-materialize/pull/598)
* Add topics options to the `materialize_sink_kafka` resource [#597](https://github.com/MaterializeInc/terraform-provider-materialize/pull/597).
  See the [Kafka documentation](https://kafka.apache.org/documentation/#topicconfigs) for available configs. For example:
  ```hcl
  topic_replication_factor = 1
  topic_partition_count    = 6
  topic_config = {
    "cleanup.policy" = "compact"
    "retention.ms"   = "86400000"
  }
  ```

### Bug Fixes

* Fix a bug in the `materialize_source_kafka` resource where the value format JSON was not processed correctly [#607](https://github.com/MaterializeInc/terraform-provider-materialize/pull/607)

### Misc

* Fix CI intermittent failing tests [#609](https://github.com/MaterializeInc/terraform-provider-materialize/pull/609)
* Fix connections data source tests [#594](https://github.com/MaterializeInc/terraform-provider-materialize/pull/594)
* Routine dependency updates: [#608](https://github.com/MaterializeInc/terraform-provider-materialize/pull/608)

## 0.8.3 - 2024-07-08

### Features

* New data source: `materialize_user` [#592](https://github.com/MaterializeInc/terraform-provider-materialize/pull/592).
  This data source allows retrieving information about existing users in an organization by email.
  It can be used together with the `materialize_user` resource for importing existing users:

  ```hcl
  # Retrieve an existing user by email
  data "materialize_user" "example" {
    email = "existing-user@example.com"
  }
  output "user_id" {
    value = data.materialize_user.example.id
  }
  ```

  Define the `materialize_user` resource and import the existing user:
  ```hcl
  resource "materialize_user" "example" {
    email = "existing-user@example.com"
  }
  ```

  Import command:
  ```sh
  # terraform import materialize_user.example ${data.materialize_user.example.id}
  ```

### Misc

* Refactor to only fetch the list of Frontegg roles once per Terraform provider invocation [#595](https://github.com/MaterializeInc/terraform-provider-materialize/pull/595).
* Improve Frontegg HTTP mock server to improve maintainability [#593](https://github.com/MaterializeInc/terraform-provider-materialize/pull/593).

## 0.8.2 - 2024-07-01

### Features

* Resource Kafka Sink: Add `headers` attribute [#569](https://github.com/MaterializeInc/terraform-provider-materialize/pull/569)
* Resource Kafka Source: Add upsert options `value_decoding_errors` attribute [#586](https://github.com/MaterializeInc/terraform-provider-materialize/pull/586)

### Misc

* Rename `BOOTSTRAP_BUILTIN_INTROSPECTION_CLUSTER_REPLICA_SIZE` [#584](https://github.com/MaterializeInc/terraform-provider-materialize/pull/584)

## 0.8.1 - 2024-06-20

### Features

* Allow creating service app passwords, which are app passwords that are
  associated with a user without an email address.

  For example, here's how you might provision an app password for a production
  dashboard application that should have the `USAGE` privilege on the
  `production_analytics` database:

  ```hcl
  resource "materialize_role" "production_dashboard" {
    name = "svc_production_dashboard"
  }

  resource "materialize_app_password" "production_dashboard_app_password" {
    name = "production_dashboard_app_password"
    type = "service"
    user = materialize_role.production_dashboard.name
    roles = ["Member"]
  }

  resource "materialize_database_grant" "database_grant_usage" {
    role_name     = materialize_role.production_dashboard.name
    privilege     = "USAGE"
    database_name = "production_analytics"
  }
  ```

* Allow skipping activation emails when creating users [#573](https://github.com/MaterializeInc/terraform-provider-materialize/pull/573)
* Allow `resource_sink_kafka` `FROM` attribute updates [#578](https://github.com/MaterializeInc/terraform-provider-materialize/pull/578)

### Misc

* Routine dependency updates: [#577](https://github.com/MaterializeInc/terraform-provider-materialize/pull/577), [#568](https://github.com/MaterializeInc/terraform-provider-materialize/pull/568), [#567](https://github.com/MaterializeInc/terraform-provider-materialize/pull/567)

## 0.8.0 - 2024-05-16

### Breaking Changes
* This release introduces a breaking change to the `materialize_source_postgres` resources configuration: [#487](https://github.com/MaterializeInc/terraform-provider-materialize/pull/487)
  * **The `schema` property is removed**: The `schema` property is removed from the `materialize_source_postgres` resource configuration. Users must now explicitly define the `table` block to specify the tables to include in the source. This change is designed to ensure consistency and predictability in the Terraform provider's behavior.
  * **The `table` block is now required**: Previously, the `table` block was optional, allowing users to specify specific tables to include in the source. Starting with version `v0.8.0`, the `table` block is now required. Users must explicitly define the tables to be included in the source. This change is designed to ensure consistency and predictability in the Terraform provider's behavior.
  * **Changes to the `table` block**: The `tables` property schema has been updated as follows:

  ```hcl
    table {
      upstream_name        = string # Required: The name of the table in the upstream database: Previously `name`
      upstream_schema_name = string # The schema of the table in the upstream database
      name                 = string # The name of the table in Materialize: Previously `alias`
      schema_name          = string # The schema of the table in Materialize
      datatabase_name      = string # The name of the database where the table will be created in Materialize
    }
  ```

  * **Migration Guide**: For a detailed guide on adapting to these changes, refer to the migration guide [here](https://github.com/MaterializeInc/terraform-provider-materialize/pull/487)

* The `subsource` read-only attribute is removed from all source resources as part of a change to align with Materialize's internal behavior.

## Misc
* Routine dependency updates: [#564](https://github.com/MaterializeInc/terraform-provider-materialize/pull/564)

## 0.7.1 - 2024-04-30

### Features
* Update `region` attribute for all resources to be `computed` [#559](https://github.com/MaterializeInc/terraform-provider-materialize/pull/559)
* Add `connection_id` attribute for `materialize_connection` data source [#553](https://github.com/MaterializeInc/terraform-provider-materialize/pull/553)

### Bug Fixes
* Check for `nil` values in `GetSliceValueString` [#552](https://github.com/MaterializeInc/terraform-provider-materialize/pull/552)
* Fix `materialize_connection_kafka` rename race condition [#561](https://github.com/MaterializeInc/terraform-provider-materialize/pull/561)

### Misc
* Routine dependency updates: [#557](https://github.com/MaterializeInc/terraform-provider-materialize/pull/557), [#558](https://github.com/MaterializeInc/terraform-provider-materialize/pull/558)

## 0.7.0 - 2024-04-24

### Breaking Changes
* **`public` schemas are no longer created by default**: In previous versions, the `materialize_database` resource automatically created a `public` schema in each new database, mimicking traditional SQL database behavior. Starting with version `v0.7.0`, this default behavior has been removed. Users must now explicitly define and manage `public` schemas within their Terraform configurations. This change is designed to align the Terraform provider's behavior more closely with its design principles, ensuring consistency and predictability.
    * **Action Required**: Explicitly define `public` schemas in your Terraform configurations if needed. Along with the required grant `USAGE` to the `PUBLIC` pseudo-role for the public schema
    * **Migration Guide**: This only affects newly created databases. Details on adapting to this change are available [here](https://github.com/MaterializeInc/terraform-provider-materialize/pull/546)

### Features
* Add scheduling attribute to the `materialize_cluster` resource [#545](https://github.com/MaterializeInc/terraform-provider-materialize/pull/545)

### Bug Fixes
* Fix an issue where resource imports were failing when using a non-default region [#550](https://github.com/MaterializeInc/terraform-provider-materialize/pull/550)

### Misc.
* Routine dependency updates [#549](https://github.com/MaterializeInc/terraform-provider-materialize/pull/549)

## 0.6.10 - 2024-04-19

### Features
* Allow `ALTER CONNECTION` updates for the following connection resources:
  * `materialize_connection_mysql` resource (#541)
  * `materialize_connection_confluent_schema_registry` resource (#540)
  * `materialize_connection_kafka` resource (#538)
  * `materialize_connection_aws_privatelink` resource (#533)
  * `materialize_connection_aws` resource (#529)

* Add support for Frontegg SCIM groups which includes the following new resources (#525):
  * `materialize_scim_group`
  * `materialize_scim_group_roles`
  * `materialize_scim_group_users`

* Add support for the key value load generator source (#537)
* New `materialize_region` resource (#535)
* Add `validate` parameter to `materialize_aws_privatelink` connection (#539)
* Remove `idle_arrangement_merge_effort` option from `materialize_cluster` (#532)

### Misc
* Add additional `materialize_connection_postgres` unit tests (#542)
* Define builtin probe cluster size (#536)
* Remove unnecessary SSH connections in Postgres tests (#531)
* Refactor the Frontegg package (#530)
* Use unique SSH conn name to fix CI flakes (#527)

## 0.6.9 - 2024-03-29

### Features
* Add `PUBLIC` pseudo-role to resource grants [#524](https://github.com/MaterializeInc/terraform-provider-materialize/pull/524)
* Add `materialize_role_parameter` resource [#522](https://github.com/MaterializeInc/terraform-provider-materialize/pull/522)
* Allow `ALTER CONNECTION` updates for `resource_connection_postgres` [#511](https://github.com/MaterializeInc/terraform-provider-materialize/pull/511)
* Allow `ALTER CONNECTION` updates for SSH tunnels [#523](https://github.com/MaterializeInc/terraform-provider-materialize/pull/523)

### BugFixes
* Fix failing environmentd bootstrap [#512](https://github.com/MaterializeInc/terraform-provider-materialize/pull/512)

### Misc

* Added acceptance tests for:
  * Cloud region data source [#521](https://github.com/MaterializeInc/terraform-provider-materialize/pull/521)
  * SCIM config resource [#520](https://github.com/MaterializeInc/terraform-provider-materialize/pull/520)
  * SCIM Groups data source [#509](https://github.com/MaterializeInc/terraform-provider-materialize/pull/509)
  * SSO config data source [#507](https://github.com/MaterializeInc/terraform-provider-materialize/pull/507)

## 0.6.8 - 2024-03-20

### Features
* Allow `region` option for data sources [#506](https://github.com/MaterializeInc/terraform-provider-materialize/pull/506)
* Remove scale factor for auction/counter load generator sources [#502](https://github.com/MaterializeInc/terraform-provider-materialize/pull/502)
* Add cluster availability zone attribute [#498](https://github.com/MaterializeInc/terraform-provider-materialize/pull/498)

### Misc
* Added acceptance tests for SSO group mapping resource [#505](https://github.com/MaterializeInc/terraform-provider-materialize/pull/505)
* Added acceptance tests for SSO default roles resource [#503](https://github.com/MaterializeInc/terraform-provider-materialize/pull/503)
* Added acceptance tests for SSO domain resource [#497](https://github.com/MaterializeInc/terraform-provider-materialize/pull/497)

## 0.6.7 - 2024-03-11

### Features
* New resource `materialize_connection_mysql` [#480](https://github.com/MaterializeInc/terraform-provider-materialize/pull/480)
* New resource `materialize_source_mysql` [#486](https://github.com/MaterializeInc/terraform-provider-materialize/pull/486)
* New resource `materialize_connection_aws` [#492](https://github.com/MaterializeInc/terraform-provider-materialize/pull/492)

### BugFixes
* Add region prefix hint message [#488](https://github.com/MaterializeInc/terraform-provider-materialize/pull/488)

### Misc
* Acceptance tests for SCIM config resource [#483](https://github.com/MaterializeInc/terraform-provider-materialize/pull/483)
* Acceptance tests for SCIM config data source [#485](https://github.com/MaterializeInc/terraform-provider-materialize/pull/485)
* Dependency updates: [#484](https://github.com/MaterializeInc/terraform-provider-materialize/pull/484), [#494](https://github.com/MaterializeInc/terraform-provider-materialize/pull/494), [#495](https://github.com/MaterializeInc/terraform-provider-materialize/pull/495)

## 0.6.6 - 2024-02-29

### Features
* Allow single system parameter data sources [#474](https://github.com/MaterializeInc/terraform-provider-materialize/pull/474)
* Allow schema rename [#450](https://github.com/MaterializeInc/terraform-provider-materialize/pull/450)

### Misc
* Acceptance tests for user resource [#477](https://github.com/MaterializeInc/terraform-provider-materialize/pull/477)
* Dependency updates: [#476](https://github.com/MaterializeInc/terraform-provider-materialize/pull/476)

## 0.6.5 - 2024-02-19

### Features
* Add support for top level PrivateLink connections to Kafka [#471](https://github.com/MaterializeInc/terraform-provider-materialize/pull/471)

## 0.6.4 - 2024-02-14

### Features
* New resource: `materialize_system_parameter` [#464](https://github.com/MaterializeInc/terraform-provider-materialize/pull/464)
* New data source: `materialize_system_parameter` [#464](https://github.com/MaterializeInc/terraform-provider-materialize/pull/464)
* Add the new `cc` cluster sizes [#467](https://github.com/MaterializeInc/terraform-provider-materialize/pull/467)

### Misc
* Mark the disk option as deprecated [#460](https://github.com/MaterializeInc/terraform-provider-materialize/pull/460)
* Dependabot updates: [#459](https://github.com/MaterializeInc/terraform-provider-materialize/pull/459)

## 0.6.3 - 2024-02-02

### BugFixes
* Fix the SSO configuration SP Entity ID definition [#456](https://github.com/MaterializeInc/terraform-provider-materialize/pull/456)

## 0.6.2 - 2024-02-02

### BugFixes
* Fix the SSO configuration SP Entity ID definition [#456](https://github.com/MaterializeInc/terraform-provider-materialize/pull/456)

## 0.6.1 - 2024-02-01

### Features
* New resource: `materialize_scim_config` [#449](https://github.com/MaterializeInc/terraform-provider-materialize/pull/449)

### BugFixes
* Allow imports for SSO resources [#453](https://github.com/MaterializeInc/terraform-provider-materialize/pull/453)
* Fix failing weekly tests [#448](https://github.com/MaterializeInc/terraform-provider-materialize/pull/448)

### Misc
* Dependabot updates: [#447](https://github.com/MaterializeInc/terraform-provider-materialize/pull/447)
* Documentation updates: [#446](https://github.com/MaterializeInc/terraform-provider-materialize/pull/446), [#453](https://github.com/MaterializeInc/terraform-provider-materialize/pull/453)

## 0.6.0 - 2024-01-23

### Breaking Changes
* Drop `SIZE` support for sources and sinks [#438](https://github.com/MaterializeInc/terraform-provider-materialize/pull/438)

### Features
* Make `cluster_name` parameter required for `materialized_view` and `index` resources [#435](https://github.com/MaterializeInc/terraform-provider-materialize/pull/435)
* Include `create_sql` for `view` and `materialized_view` [#436](https://github.com/MaterializeInc/terraform-provider-materialize/pull/436)
* New resources: [#442](https://github.com/MaterializeInc/terraform-provider-materialize/pull/442)
  * `materialize_sso_config`: Manages [SSO configuration](https://materialize.com/docs/manage/access-control/sso/) details
  * `materialize_sso_default_roles`: Manages SSO default roles
  * `materialize_sso_domain`: Manages SSO domains
  * `materialize_sso_group_mappings`: Manages SSO group mappings
* New data sources:
  * `materialize_scim_configs`: Fetches SCIM configuration details
  * `materialize_scim_groups`: Fetches SCIM group details
  * `materialize_sso_config`: Fetches SSO configuration details

### Misc
* Add Tests for `INCLUDE KEY AS` for kafka sources [#439](https://github.com/MaterializeInc/terraform-provider-materialize/pull/439)
* Mark comments as public preview [#440](https://github.com/MaterializeInc/terraform-provider-materialize/pull/440)
* Dependabot updates: [#441](https://github.com/MaterializeInc/terraform-provider-materialize/pull/441), [#443](https://github.com/MaterializeInc/terraform-provider-materialize/pull/443)

## 0.5.0 - 2024-01-10

### Features
* Introduced a unified interface for managing both global and regional resources.
* Implemented single authentication using an app password for all operations.
* Added dynamic client allocation for managing different resource types.
* Enhanced provider configuration with parameters for default settings and optional endpoint overrides.
* New resources:
  * App passwords: `materialize_app_password`.
  * User management `materialize_user`.
* Added data sources for fetching region details (`materialize_region`).
* Implemented support for establishing SQL connections across multiple regions.
* Introduced a new `region` parameter in all resource and data source configurations. This allows users to specify the region for resource creation and data retrieval.

### Breaking Changes
* **Provider Configuration Changes**:
  * Deprecated the `host`, `port`, and `user` parameters in the provider configuration. These details are now derived from the app password.
  * Retained only the `password` definition in the provider configuration. This password is used to fetch all necessary connection information.
* **New `region` Configuration**:
  * Introduced a new `default_region` parameter in the provider configuration. This allows users to specify the default region for resource creation.
  * The `default_region` parameter can be overridden in specific resource configurations if a particular resource needs to be created in a non-default region.

  ```hcl
  provider "materialize" {
    password       = var.materialize_app_password
    default_region = "aws/us-east-1"
  }

  resource "materialize_cluster" "cluster" {
    name   = "cluster"
    region = "aws/us-west-2"
  }
  ```

### Misc
* Mock Services for Testing:
  * Added a new mocks directory, which includes mock services for the Cloud API and the FrontEgg API.
  * These mocks are intended for local testing and CI, facilitating development and testing without the need for a live backend.

### Migration Guide
* Before upgrading to `v0.5.0`, users should ensure that they have upgraded to `v0.4.x` which introduced the Terraform state migration necessary for `v0.5.0`. After upgrading to `v0.4.x`, users should run `terraform plan` to ensure that the state migration has completed successfully.
* Users upgrading to `v0.5.0` should update their provider configurations to remove the `host`, `port`, and `user` parameters and ensure that the `password` parameter is set with the app password.
* For managing resources across multiple regions, users should specify the `default_region` parameter in their provider configuration or override it in specific resource blocks as needed using the `region` parameter.

## 0.4.3 - 2024-01-08

### Breaking Changes
* Rename "default" cluster to "quickstart" as part of a change on the Materialize side [#423](https://github.com/MaterializeInc/terraform-provider-materialize/pull/423)

### Misc
* Dependabot updates [#427](https://github.com/MaterializeInc/terraform-provider-materialize/pull/427)
* Change the user of the scheduled tests [#428](https://github.com/MaterializeInc/terraform-provider-materialize/pull/428)

## 0.4.2 - 2024-01-02

### Features
* Add `COMPRESSION TYPE`` option to `materialize_sink_kafka` resource [#414](https://github.com/MaterializeInc/terraform-provider-materialize/pull/414)

### BugFixes
* Fix Kafka offset acceptance tests [#418](https://github.com/MaterializeInc/terraform-provider-materialize/pull/418)

### Misc
* Include additional tests for subsource [#413](https://github.com/MaterializeInc/terraform-provider-materialize/pull/413)
* Dependabot updates [#416](https://github.com/MaterializeInc/terraform-provider-materialize/pull/416), [#415](https://github.com/MaterializeInc/terraform-provider-materialize/pull/415)

## 0.4.1 - 2023-12-12

### Features
* Allow Avro comments (`avro_doc_type` and `avro_doc_column`) for resource `materialize_sink_kafka` [#373](https://github.com/MaterializeInc/terraform-provider-materialize/pull/373)

### Misc
* Include additional acceptance tests for datasources [#410](https://github.com/MaterializeInc/terraform-provider-materialize/issues/410)

## 0.4.0 - 2023-12-12

### Features
* Improved ID structuring in Terraform state file with region-prefixed IDs, enhancing state management to allow supporting new features like managing cloud resources ([#400](https://github.com/MaterializeInc/terraform-provider-materialize/issues/400), [#401](https://github.com/MaterializeInc/terraform-provider-materialize/issues/401), [#402](https://github.com/MaterializeInc/terraform-provider-materialize/issues/402), and [#406](https://github.com/MaterializeInc/terraform-provider-materialize/issues/406))

## 0.3.4 - 2023-12-06

### Features
* Add `ssh_tunnel` as a broker level attribute for `materialize_connection_kafka`. `ssh_tunnel` can be applied as a top level attribute (the default for all brokers) or both the individual broker level [#366](https://github.com/MaterializeInc/terraform-provider-materialize/pull/366)

### BugFixes
* Allow `PUBLIC` as `grantee` for default grant resources [#397](https://github.com/MaterializeInc/terraform-provider-materialize/issues/397)

## 0.3.3 - 2023-11-30

### Features
* Add `default` to columns when defining a `materialize_table` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)
* Add `expose_progress` to `materialize_source_load_generator` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)
* Support [row type](https://materialize.com/docs/sql/create-type/#row-properties) in `materialize_type` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)

### BugFixes
* Fix `expose_progress` in `materialize_source_postgres` and `materialize_source_kafka` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)
* Fix `start_offset` in `materialize_source_kafka` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)
* Allow `replication_factor` of 0 for `materialize_cluster` [#390](https://github.com/MaterializeInc/terraform-provider-materialize/pull/390)

### Misc
* Set `replication_factor` as computed in `materialize_cluster` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)

### Breaking Changes
* Remove `session_variables` from `materialize_role` [#374](https://github.com/MaterializeInc/terraform-provider-materialize/pull/374)

## 0.3.2 - 2023-11-24

### Features

### BugFixes
* Fix default grant read [#381](https://github.com/MaterializeInc/terraform-provider-materialize/pull/381)

### Misc

## 0.3.1 - 2023-11-21

### Features
* Add `security_protocol` to `materialize_connection_kafka` [#365](https://github.com/MaterializeInc/terraform-provider-materialize/pull/365)

### BugFixes

* Handle `user` values that contain special characters, without requiring manual
  URL escaping (e.g., escaping `you@corp.com` as `you%40corp.com`) [#372](https://github.com/MaterializeInc/terraform-provider-materialize/pull/372)
* Load generator source `TPCH` requires `ALL TABLES` [#377](https://github.com/MaterializeInc/terraform-provider-materialize/pull/377)
* Improve grant reads [#378](https://github.com/MaterializeInc/terraform-provider-materialize/pull/378)

### Misc
* `materialize_cluster_replica` is deprecated [#370](https://github.com/MaterializeInc/terraform-provider-materialize/pull/370)
* Raise `max_clusters` for testing [#371](https://github.com/MaterializeInc/terraform-provider-materialize/pull/371)

## 0.3.0 - 2023-11-16

### Features
* Add `key_not_enforced` to `materialize_sink_kafka` [#361](https://github.com/MaterializeInc/terraform-provider-materialize/pull/361)

### BugFixes
* Fix a bug where topics were defined after keys in `materialize_sink_kafka` create statements [#358](https://github.com/MaterializeInc/terraform-provider-materialize/pull/358)
* Correct `ForceNew` for column attributes in `materialize_table` [#363](https://github.com/MaterializeInc/terraform-provider-materialize/pull/363)

### Misc
* Update go.mod version to `1.20` [#369](https://github.com/MaterializeInc/terraform-provider-materialize/pull/369)

### Breaking Changes
* Previously, blocks within resources that included optional `schema_name` and `database_name` attributes would inherit the top level attributes of the resource if set. So in the following example:
  ```
  resource "materialize_source_postgres" "example_source_postgres" {
    name          = "source_postgres"
    schema_name   = "my_schema"
    database_name = "my_database"

    postgres_connection {
        name          = "postgres_connection"
    }
  }
  ```
  The Postgres connection would have the schema name of `my_schema` and database name `my_database`. Now, if `schema_name` or `database_name` are not set, they will use the same defaults as top level attributes (`public` for schema and `materialize` for database) [#353](https://github.com/MaterializeInc/terraform-provider-materialize/pull/353)

## 0.2.2 - 2023-11-10

### Features
* Include detail and hint messages for SQL errors [#354](https://github.com/MaterializeInc/terraform-provider-materialize/pull/354)

### BugFixes

### Misc

## 0.2.1 - 2023-11-09

### Features
* Support `ASSERT NOT NULL` for materialized view resource [#341](https://github.com/MaterializeInc/terraform-provider-materialize/pull/341)

### BugFixes

### Misc
* Update testing plugin [#345](https://github.com/MaterializeInc/terraform-provider-materialize/pull/345)

### Breaking Changes
* Update header attributes for `materialize_source_webhook`. Adds `include_header` and is now a complex type `include_headers` and no longer boolean [#346](https://github.com/MaterializeInc/terraform-provider-materialize/pull/346)

## 0.2.0 - 2023-10-30

### Features

### BugFixes

### Misc

### Breaking Changes
* Provider configuration parameters so that they are consistent across all components [#339](https://github.com/MaterializeInc/terraform-provider-materialize/pull/339):
    * The configuration variable `username` is changed to `user`
    * The environment variable `MZ_PW` is changed to `MZ_PASSWORD`

## 0.1.14 - 2023-10-25

### Features

### BugFixes
* Fix `grantRead` failures if the underlying object that the grant is on has been dropped [#338](https://github.com/MaterializeInc/terraform-provider-materialize/pull/338)

### Misc
* Prevent force new for comments on cluster replicas, indexes and roles [#333](https://github.com/MaterializeInc/terraform-provider-materialize/pull/333)
* Mask the local sizes for cluster replicas used by Docker [#355](https://github.com/MaterializeInc/terraform-provider-materialize/pull/335)

## 0.1.13 - 2023-10-12

### Features
* Support for `COMMENTS` on resources [#324](https://github.com/MaterializeInc/terraform-provider-materialize/pull/324)

### BugFixes

### Misc

## 0.1.12 - 2023-09-14

### Features

### BugFixes
* Fix Postgres source `schema` Attribute [#314](https://github.com/MaterializeInc/terraform-provider-materialize/pull/314)
* Require `FOR ALL TABLES` Multi Output Sources [#310](https://github.com/MaterializeInc/terraform-provider-materialize/pull/310)

### Misc

## 0.1.11 - 2023-09-07

### Features

### BugFixes
* Add support for format `JSON` in Kafka source [#305](https://github.com/MaterializeInc/terraform-provider-materialize/pull/305)

### Misc

### Breaking Changes
* Remove `Table`` attributes for load gen source [#303](https://github.com/MaterializeInc/terraform-provider-materialize/pull/303)

## 0.1.10 - 2023-09-01

### Features

### BugFixes
* Fix `ALL ROLES` for default grants [#300](https://github.com/MaterializeInc/terraform-provider-materialize/pull/300)

### Misc

## 0.1.9 - 2023-08-31

### Features
* Support FOR SCHEMAS for postgres source [#262](https://github.com/MaterializeInc/terraform-provider-materialize/pull/262)

### BugFixes
* Remove unnecessary default privilege attributes [#294](https://github.com/MaterializeInc/terraform-provider-materialize/pull/294)

### Misc

## 0.1.8 - 2023-08-24

### Features
* New resource `materialize_source_webhook` for [Webhook Sources](https://materialize.com/docs/sql/create-source/webhook/) [#271](https://github.com/MaterializeInc/terraform-provider-materialize/pull/271)
* Support `disk` attribute for clusters and replicas [#279](https://github.com/MaterializeInc/terraform-provider-materialize/pull/279)

### BugFixes

### Misc
* Include missing attributes for managed cluster data sources [#282](https://github.com/MaterializeInc/terraform-provider-materialize/pull/282)
* Support key rotation for SSH tunnels [#278](https://github.com/MaterializeInc/terraform-provider-materialize/pull/278)

## 0.1.7 - 2023-08-17

### Features
* Support for `ADD|DROP` tables with postgres sources [#265](https://github.com/MaterializeInc/terraform-provider-materialize/pull/265)
* Additional attributes for managed clusters [#275](https://github.com/MaterializeInc/terraform-provider-materialize/pull/275)

### BugFixes

### Misc
* Consistent documentation for common attributes [#276](https://github.com/MaterializeInc/terraform-provider-materialize/pull/276)

## 0.1.6 - 2023-08-09

### Features

### BugFixes
* Correct replica sizes >xlarge [#268](https://github.com/MaterializeInc/terraform-provider-materialize/pull/268)

### Misc

## 0.1.5 - 2023-08-07

### Features
* Include `subsource` as computed attribute for sources [#263](https://github.com/MaterializeInc/terraform-provider-materialize/pull/263)

### BugFixes
* Remove managed clusters testing flag [#261](https://github.com/MaterializeInc/terraform-provider-materialize/pull/261)

### Misc

### Breaking Changes
* Remove `ownership` for cluster replica resource [#259](https://github.com/MaterializeInc/terraform-provider-materialize/pull/259)
* Require `target_role_name` for all default privilege resources [#260](https://github.com/MaterializeInc/terraform-provider-materialize/pull/260)
* Require `col_expr` for index resources [#220](https://github.com/MaterializeInc/terraform-provider-materialize/pull/220)

## 0.1.4 - 2023-07-27

### Features

### BugFixes
* Fix removing grants outside of Terraform state [#245](https://github.com/MaterializeInc/terraform-provider-materialize/pull/245)

### Misc

## 0.1.3 - 2023-07-27

### Features
* Support `INCLUDE KEY AS <name>` for Kafka sources [#250](https://github.com/MaterializeInc/terraform-provider-materialize/pull/250)

### BugFixes
* Fix Default type grants case sensitivity [#247](https://github.com/MaterializeInc/terraform-provider-materialize/pull/247)
* Remove Kafka Source Primary Key [#243](https://github.com/MaterializeInc/terraform-provider-materialize/pull/243)

### Misc
* RBAC Refactor [#234](https://github.com/MaterializeInc/terraform-provider-materialize/pull/234)

## 0.1.2 - 2023-07-17

### Features
* Include `WITH (VALIDATE = false)` for testing [#236](https://github.com/MaterializeInc/terraform-provider-materialize/pull/236)

### BugFixes
* Fix identifier quoting [#239](https://github.com/MaterializeInc/terraform-provider-materialize/pull/239)

### Misc

## 0.1.1 - 2023-07-14

### Features

### BugFixes
* Qualify role name in grant resources [#235](https://github.com/MaterializeInc/terraform-provider-materialize/pull/235)

### Misc

## 0.1.0 - 2023-07-11

### Features
* Revised RBAC resources [#218](https://github.com/MaterializeInc/terraform-provider-materialize/pull/218). A full overview of the Terraform RBAC resources can be found in the `rbac.md`
* Support Managed Clusters [#216](https://github.com/MaterializeInc/terraform-provider-materialize/pull/216)
* Support `FORMAT JSON` for sources [#227](https://github.com/MaterializeInc/terraform-provider-materialize/pull/227)
* Support `EXPOSE PROGRESS` for kafka and postgres sources [#213](https://github.com/MaterializeInc/terraform-provider-materialize/pull/213)

### BugFixes
* Rollback resource creation if ownership query fails [#221](https://github.com/MaterializeInc/terraform-provider-materialize/pull/221)

### Misc
* Table context read includes column attributes [#215](https://github.com/MaterializeInc/terraform-provider-materialize/pull/215)

### Breaking Changes
* As part of the [#218](https://github.com/MaterializeInc/terraform-provider-materialize/pull/218) grant resources introduced in `0.0.9` have been renamed from `materialize_grant_{object}` to `materialize_{object}_grant`

## 0.0.9 - 2023-06-23

### Features
* Resource type `grants` ([#191](https://github.com/MaterializeInc/terraform-provider-materialize/pull/191), [#205](https://github.com/MaterializeInc/terraform-provider-materialize/pull/205), [#209](https://github.com/MaterializeInc/terraform-provider-materialize/pull/209))
* Enable resource and data source `roles` [#206](https://github.com/MaterializeInc/terraform-provider-materialize/pull/206)
* Add attribute `ownership_role` to existing resources ([#208](https://github.com/MaterializeInc/terraform-provider-materialize/pull/208), [#211](https://github.com/MaterializeInc/terraform-provider-materialize/pull/211))

### BugFixes

### Misc

## 0.0.8 - 2023-06-15

### Features
* Include acceptance tests ([#177](https://github.com/MaterializeInc/terraform-provider-materialize/pull/177), [#198](https://github.com/MaterializeInc/terraform-provider-materialize/pull/198), [#200](https://github.com/MaterializeInc/terraform-provider-materialize/pull/200), [#201](https://github.com/MaterializeInc/terraform-provider-materialize/pull/201))

### BugFixes
* Fixes for resource updates (included as part of acceptance test coverage)
* Correct schema index read [#202](https://github.com/MaterializeInc/terraform-provider-materialize/pull/202)
* Attributes missing force new ([#188](https://github.com/MaterializeInc/terraform-provider-materialize/pull/188), [#189](https://github.com/MaterializeInc/terraform-provider-materialize/pull/189))

### Misc
* Include `application_name` in connection string [#184](https://github.com/MaterializeInc/terraform-provider-materialize/pull/184)

## 0.0.7 - 2023-06-07

### Features

### BugFixes
* Handle missing resources on refresh [#176](https://github.com/MaterializeInc/terraform-provider-materialize/pull/176)
* Typo in Privatelink Connection [#182](https://github.com/MaterializeInc/terraform-provider-materialize/pull/182)

### Misc

## 0.0.6 - 2023-05-31

### Features
* Resource and data source [Type](https://materialize.com/docs/sql/create-type/)
* Support for load generator type [Marketing](https://materialize.com/docs/sql/create-source/load-generator/#marketing)

### BugFixes

### Misc
* Refactor of `materialize` package ([#164](https://github.com/MaterializeInc/terraform-provider-materialize/pull/164), [#161](https://github.com/MaterializeInc/terraform-provider-materialize/pull/161), [#158](https://github.com/MaterializeInc/terraform-provider-materialize/pull/158))
* Improvements to documentation

## 0.0.5 - 2023-05-18

### Features
* Include datasource `materialize_egress_ips`

### BugFixes
* Remove improper validation for cluster replica availability zones
* Include `3xsmall` as a valid size

### Misc
* Update index queries to use `mz_objects`

## 0.0.4 - 2023-05-01

### Features
* Include `cluster_name` as a read parameter for the Materialized view query
* Include SSH keys in SSH connection resource

### BugFixes
* Cleanup `resources` Functions
* Fix Slice Params

### Misc

## 0.0.3 - 2023-04-20

### Features
* Adds `principal` property to the AWS PrivateLink connection resource

### BugFixes

### Misc
* Remove unnecessary type property
* Dependabot updates

## 0.0.2 - 2023-04-18

### Features

### BugFixes
* Fixes to datasources and added coverage to integration tests
* Fixes to `UpdateContext` to resources and added coverage to unit tests

### Misc
* Change the Go import path

## 0.0.1 - 2023-04-06

Initial release.
