package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

//--prelude--

// ContractError is a declared error of an operation (#[MapError]): HTTP status, machine code, message
// template whose :field placeholders are filled from the request input. Return one from a handler.
type ContractError struct {
	Status  int
	Code    string
	Message string
}

func (e *ContractError) Error() string { return e.Code }

// inField says where a request field travels (path|query|body), its scalar kind for coercion and its default.
type inField struct {
	Name    string
	In      string
	Kind    string
	Default any
}

var placeholder = regexp.MustCompile(`:(\w+)`)

func fill(tpl string, in map[string]any) string {
	return placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
		switch v := in[m[1:]].(type) {
		case string:
			return v
		case int64, float64, bool, json.Number:
			return fmt.Sprint(v)
		}
		return m
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	if v != nil {
		ensureSlices(reflect.ValueOf(v))
	}
	b, err := json.Marshal(v)
	if err != nil {
		status, b = http.StatusInternalServerError, []byte(`{"message":"Server Error"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

// ensureSlices turns nil slices into empty ones so lists encode as [] (what PHP and Rust send).
func ensureSlices(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			ensureSlices(v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				ensureSlices(v.Field(i))
			}
		}
	case reflect.Slice:
		if v.IsNil() {
			if v.CanSet() {
				v.Set(reflect.MakeSlice(v.Type(), 0, 0))
			}
			return
		}
		for i := range v.Len() {
			ensureSlices(v.Index(i))
		}
	}
}

func coerce(kind, s string) any {
	switch kind {
	case "int":
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n
		}
	case "float":
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f
		}
	case "bool":
		switch s {
		case "true", "1":
			return true
		case "false", "0":
			return false
		}
	}
	return s
}

// readInput merges path, query and JSON body like the PHP lane does, then fills defaults.
func readInput(r *http.Request, fields []inField) map[string]any {
	var body map[string]any
	for _, f := range fields {
		if f.In == "body" {
			dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4<<20))
			dec.UseNumber()
			if dec.Decode(&body) != nil {
				body = nil
			}
			break
		}
	}
	in := map[string]any{}
	for _, f := range fields {
		var v any
		present := false
		switch f.In {
		case "path":
			v, present = coerce(f.Kind, r.PathValue(f.Name)), true
		case "query":
			if s := r.URL.Query().Get(f.Name); s != "" {
				v, present = coerce(f.Kind, s), true
			}
		default:
			v, present = body[f.Name]
		}
		if v == nil && f.Default != nil {
			v, present = f.Default, true
		}
		if present {
			in[f.Name] = v
		}
	}
	return in
}

// fail maps a handler error to the shared error shapes: declared error, validation failure, or 500.
func fail(w http.ResponseWriter, err error, in map[string]any) {
	var ce *ContractError
	var ve *laneshift.ValidationErrors
	switch {
	case errors.As(err, &ce):
		writeJSON(w, ce.Status, map[string]string{"message": fill(ce.Message, in), "code": ce.Code})
	case errors.As(err, &ve):
		ve.Write(w)
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Server Error"})
	}
}

func serve[Req, Res any](w http.ResponseWriter, r *http.Request, fields []inField, rules []laneshift.FieldRule, status int, timeout time.Duration, h func(context.Context, Req) (Res, error)) {
	in := readInput(r, fields)
	valid, errs := laneshift.ValidatorMakeOrdered(in, rules).Validate()
	if errs != nil {
		errs.Write(w)
		return
	}
	var req Req
	if b, err := json.Marshal(valid); err != nil || json.Unmarshal(b, &req) != nil {
		fail(w, errors.New("contracts: cannot decode request"), in)
		return
	}
	ctx := r.Context()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	res, err := h(ctx, req)
	if err != nil {
		fail(w, err, in)
		return
	}
	writeJSON(w, status, &res)
}

var _ = strings.TrimSpace
