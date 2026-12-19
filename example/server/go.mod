module github.com/nilproj/grapher/example

go 1.26.5

replace github.com/nilproj/grapher => ../..

require (
	github.com/nilproj/grapher v0.0.0-00010101000000-000000000000
	github.com/rs/cors v1.11.1
)

require github.com/graph-gophers/graphql-go v1.11.2
