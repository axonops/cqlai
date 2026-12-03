// Package session holds the state a cqlai session keeps outside the database
// connection: the current keyspace, the output format and whether dangerous
// commands need confirmation. It is safe for concurrent use.
package session
