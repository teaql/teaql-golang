module retail-insight-service-core-workspace/example

go 1.18

require (
	github.com/teaql/teaql-golang v0.7.0
	retail-insight-service-core-workspace/lib v0.0.0
)

require (
	github.com/mattn/go-sqlite3 v1.14.16 // indirect
	github.com/shopspring/decimal v1.4.0 // indirect
)

replace github.com/teaql/teaql-golang => ../..

replace retail-insight-service-core-workspace/lib => ./golang-lib-core
