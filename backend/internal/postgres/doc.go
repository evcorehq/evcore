// Package postgres keeps the data of the CSMS in PostgreSQL, in the schema
// csms. The engine has its own tables in the same database.
//
// [Migrate] makes the tables, and runs at each start. Then there is one type
// for each kind of data, all built from the same connection: the tokens, the
// sites, the sessions, the users, the programs, the roles, the logins, the
// certificates and the audit log. Each one implements the store interface of
// the package that uses it, such as signin.Store for [Logins].
//
// The SQL is in the folder queries. The package gen has the code that sqlc
// makes from it.
package postgres
