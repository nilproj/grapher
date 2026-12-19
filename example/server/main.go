package main

import (
	"net/http"

	"github.com/graph-gophers/graphql-go"
	"github.com/nilproj/grapher"
	"github.com/rs/cors"
)

var gql = `
	type Query {
		hello: String!
	}
`

type resolver struct {
}

func (*resolver) Hello() string {
	return "Grapher Example"
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/graphql", &grapher.Handler{
		Schema: graphql.MustParseSchema(gql, &resolver{}),
	})

	http.ListenAndServe(":8080", cors.AllowAll().Handler(mux))
}
