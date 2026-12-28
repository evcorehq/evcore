// Package gen has the queries of the CSMS as Go functions. sqlc makes it from
// the SQL in the folders queries and migrations of the package postgres.
//
// Do not change the other files by hand: change the SQL and run sqlc, as
// sqlc.yaml says. Only the package postgres uses this one, and turns its rows
// into the types of the other packages.
package gen
