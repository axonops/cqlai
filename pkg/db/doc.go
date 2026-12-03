// Package db connects to Apache Cassandra and runs CQL against it. It is the
// library behind the cqlai command and can be imported by other Go modules.
//
// A Session wraps a gocql session. Create one with NewSessionWithOptions,
// run statements with QueryPage (one page at a time, with a page state to
// continue from) or ExecuteCQLQuery (a QueryResult, or an error), and read
// cluster and schema metadata with the Describe* methods and GetSchemaCache.
// Close the session when done.
//
// NewSessionWithOptions starts from the same configuration as the cqlai
// command (cqlai.json, cqlshrc and CQLAI_* environment variables, or
// SessionOptions.ConfigFile) and applies the options on top of it.
//
// The API is not yet at v1: minor releases may still change it.
package db
