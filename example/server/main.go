package main

import (
	"net/http"
	"time"

	"github.com/graph-gophers/graphql-go"
	"github.com/nilproj/grapher"
	"github.com/rs/cors"
)

var gql = `
	type Query {
		hello: String!
	}

	type Subscription {
		tick: String!
	}
`

type resolver struct{}

func (*resolver) Hello() string {
	return "Grapher Example"
}

func (*resolver) Tick() <-chan string {
	ch := make(chan string)
	ticker := time.NewTicker(time.Second)

	go func() {
		for range 10 {
			t := <-ticker.C
			ch <- t.Format(time.RFC3339)
		}

		ticker.Stop()
		close(ch)
	}()

	return ch
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/graphql", &grapher.Handler{
		Schema: graphql.MustParseSchema(gql, &resolver{}),
	})

	http.ListenAndServe(":8080", cors.AllowAll().Handler(mux))
}
