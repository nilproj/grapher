package grapher

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"

	"github.com/graph-gophers/graphql-go"
)

const mimeMultipart = "multipart/mixed"

type params struct {
	Query         string         `json:"query"`
	OperationName string         `json:"operationName"`
	Variables     map[string]any `json:"variables"`
}

type Handler struct {
	Schema *graphql.Schema
}

var _ http.Handler = (*Handler)(nil)

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var p params
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var err error
		if strings.Contains(r.Header.Get("Accept"), mimeMultipart) {
			err = h.subscribe(w, r, p)
		} else {
			err = h.exec(w, r, p)
		}

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	default:
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (h *Handler) exec(w http.ResponseWriter, r *http.Request, p params) error {
	res := h.Schema.Exec(r.Context(), p.Query, p.OperationName, p.Variables)

	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(res)
}

func (h *Handler) subscribe(w http.ResponseWriter, r *http.Request, p params) error {
	ctx := r.Context()
	ch, err := h.Schema.Subscribe(ctx, p.Query, p.OperationName, p.Variables)
	if err != nil {
		return err
	}

	mw := multipart.NewWriter(w)
	defer mw.Close()

	w.Header().Set("Content-Type", fmt.Sprintf("%s;boundary=%q", mimeMultipart, mw.Boundary()))

	for {
		select {
		case <-ctx.Done():
			return nil
		case v, ok := <-ch:
			if !ok {
				return nil
			}

			h := make(textproto.MIMEHeader)
			h.Set("Content-Type", "application/json")

			p, err := mw.CreatePart(h)
			if err != nil {
				return err
			}

			if err := json.NewEncoder(p).Encode(v); err != nil {
				return err
			}

			w.(http.Flusher).Flush()
		}
	}
}
